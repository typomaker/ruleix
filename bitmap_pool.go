package ruleix

import (
	"sync"

	"github.com/RoaringBitmap/roaring/v2"
)

const (
	nativeBatchFlag uint8 = 1 << iota
	singleQueryFlag
)

type bitmapPool struct {
	pool           sync.Pool
	rankedPool     sync.Pool
	local          []localNodeCache
	allPlans       map[any]*localAllPlan
	cacheEpoch     uint64
	partial        localAllIntersection
	candidateMask  *localCandidateMask
	inspectors     *localInspectorRuntimeChunk
	nodeObservers  []cacheObservers
	rootRuntime    *inspectorRuntime
	rootObserver   inspectorRuntimeObserver
	observeRuntime bool
	searchFlags    uint8
	// Occupies padding. A full posting is an identity operand for And.
	fullPostingSize uint32
}

func (p *bitmapPool) isNativeBatch() bool { return p.searchFlags&nativeBatchFlag != 0 }
func (p *bitmapPool) isSingleQuery() bool { return p.searchFlags&singleQueryFlag != 0 }

// Both layouts allocate the context and its mode-specific storage together.
type plainLocalBitmapPool struct {
	pool bitmapPool
	mask localCandidateMask
}

type observedLocalBitmapPool struct {
	pool       bitmapPool
	inspectors localInspectorRuntimeChunk
}

type localInspectorRuntime struct {
	shared *inspectorRuntime
	values inspectorRuntimeValues
}

type localInspectorRuntimeChunk struct {
	items [8]localInspectorRuntime
	n     uint8
	next  *localInspectorRuntimeChunk
}

func (p *bitmapPool) inspectorObserver(shared *inspectorRuntime) inspectorRuntimeObserver {
	if p.local == nil {
		return inspectorRuntimeObserver{shared: shared}
	}
	if p.inspectors == nil {
		p.inspectors = &localInspectorRuntimeChunk{}
	}
	chunk := p.inspectors
	for {
		for i := range int(chunk.n) {
			if chunk.items[i].shared == shared {
				return inspectorRuntimeObserver{shared: shared, local: &chunk.items[i].values}
			}
		}
		if int(chunk.n) < len(chunk.items) {
			i := chunk.n
			chunk.n++
			chunk.items[i].shared = shared
			return inspectorRuntimeObserver{shared: shared, local: &chunk.items[i].values}
		}
		if chunk.next == nil {
			chunk.next = &localInspectorRuntimeChunk{}
		}
		chunk = chunk.next
	}
}

func (p *bitmapPool) flushInspectorMetrics() {
	for chunk := p.inspectors; chunk != nil; chunk = chunk.next {
		for i := range int(chunk.n) {
			entry := &chunk.items[i]
			v, dst := &entry.values, entry.shared
			dst.candidateChecks.Add(v.candidateChecks)
			dst.rangePrunings.Add(v.rangePrunings)
			dst.emptyResults.Add(v.emptyResults)
			dst.cacheHits.Add(v.cacheHits)
			dst.cacheMisses.Add(v.cacheMisses)
			dst.cacheAdmissions.Add(v.cacheAdmissions)
			dst.cacheEvictions.Add(v.cacheEvictions)
			dst.cacheExpansions.Add(v.cacheExpansions)
			for bin := range v.cardinality {
				dst.cardinality[bin].Add(v.cardinality[bin])
			}
			entry.values = inspectorRuntimeValues{}
		}
	}
}

// maxPooledBitmapBytes bounds the live Roaring container memory represented by
// a bitmap returned to the pool. Bitmap.Clear deliberately retains the backing
// arrays of the top-level container index, so pooling an unusually wide bitmap
// can otherwise make a short-lived search burst raise the pool's memory floor.
// 64 KiB keeps the common small and medium scratch bitmaps reusable while
// discarding bitmaps large enough to have accumulated many containers.
const maxPooledBitmapBytes = 64 << 10

type rankedBitmap struct {
	bits     *roaring.Bitmap
	card     uint64
	childIdx int
	flags    uint8
}

type rankedBitmapBuffer struct {
	items []rankedBitmap
	mask  []uint64
}

func newBitmapPool() *bitmapPool {
	p := &bitmapPool{observeRuntime: true}
	p.initScratchPools()
	return p
}

func (p *bitmapPool) initScratchPools() {
	p.pool.New = func() interface{} { return roaring.New() }
	p.rankedPool.New = func() interface{} {
		return &rankedBitmapBuffer{items: make([]rankedBitmap, 0, 16)}
	}
}

func newLocalBitmapPool(nodes int, configured ...[][]*inspectorRuntime) *bitmapPool {
	var p *bitmapPool
	var inspectors [][]*inspectorRuntime
	if len(configured) == 0 {
		plain := &plainLocalBitmapPool{}
		p = &plain.pool
		p.candidateMask = &plain.mask
	} else {
		observed := &observedLocalBitmapPool{}
		p = &observed.pool
		p.inspectors = &observed.inspectors
		inspectors = configured[0]
	}
	p.initScratchPools()
	p.local = make([]localNodeCache, nodes)
	if inspectors != nil {
		p.observeRuntime = true
		p.nodeObservers = make([]cacheObservers, nodes)
		for id, runtimes := range inspectors {
			for _, runtime := range runtimes {
				p.nodeObservers[id].push(p.inspectorObserver(runtime))
			}
		}
	}
	return p
}

func (p *bitmapPool) observersFor(id nodeID) *cacheObservers {
	if int(id) >= len(p.nodeObservers) || p.nodeObservers[id].n == 0 {
		return nil
	}
	observers := p.nodeObservers[id]
	return &observers
}

func (p *bitmapPool) bindRootInspector(runtime *inspectorRuntime) {
	if runtime == nil || p.rootRuntime == runtime {
		return
	}
	p.rootRuntime = runtime
	p.observeRuntime = true
	p.rootObserver = p.inspectorObserver(runtime)
}

func (p *bitmapPool) rootInspectorObserver(runtime *inspectorRuntime) inspectorRuntimeObserver {
	if p.local != nil && p.rootRuntime == runtime {
		return p.rootObserver
	}
	return p.inspectorObserver(runtime)
}
func (p *bitmapPool) resetLocal() {
	p.searchFlags = 0
	p.partial = localAllIntersection{}
	if p.candidateMask != nil {
		*p.candidateMask = localCandidateMask{}
	}
	p.flushInspectorMetrics()
	for _, plan := range p.allPlans {
		plan.resetResults(p)
		plan.valid = false
	}
	p.allPlans = nil
	p.cacheEpoch++
	for i := range p.local {
		if node := &p.local[i]; !node.empty() {
			node.reset(p)
		}
	}
}

func (p *bitmapPool) invalidateResultCache() {
	for _, plan := range p.allPlans {
		plan.valid = false
	}
}
func (p *bitmapPool) get() *roaring.Bitmap {
	bm := p.pool.Get().(*roaring.Bitmap)
	bm.Clear()
	bm.SetCopyOnWrite(true)
	return bm
}
func (p *bitmapPool) put(bm *roaring.Bitmap) {
	if p.local == nil && bm.GetSizeInBytes() > maxPooledBitmapBytes {
		return
	}
	bm.Clear()
	p.pool.Put(bm)
}
func (p *bitmapPool) getRanked(n int) *rankedBitmapBuffer {
	buffer := p.rankedPool.Get().(*rankedBitmapBuffer)
	if cap(buffer.items) < n {
		buffer.items = make([]rankedBitmap, n)
	} else {
		buffer.items = buffer.items[:n]
	}
	return buffer
}
func (p *bitmapPool) putRanked(buffer *rankedBitmapBuffer) {
	clear(buffer.items)
	buffer.items = buffer.items[:0]
	clear(buffer.mask)
	buffer.mask = buffer.mask[:0]
	p.rankedPool.Put(buffer)
}
