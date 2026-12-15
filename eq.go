package ruleix

import (
	"slices"
	"unsafe"

	"github.com/RoaringBitmap/roaring/v2"
)

// equalityArrayLimit keeps small postings inline; larger lists use Roaring
// once its fixed bitmap/container overhead is amortized.
const equalityArrayLimit = 32

// equalitySet avoids allocating a full Roaring bitmap for the overwhelmingly
// common one-ID equality value. Canonical IDs usually arrive in increasing
// order; repeated external IDs may arrive out of order, so add keeps the small
// representation sorted for binary duplicate checks and Roaring conversion.
type equalitySet struct {
	bits           *roaring.Bitmap
	data           *uint32
	single         uint32
	size, capacity uint8
	source         physicalSourceID
	class          uint32
}

// Short lists never grow past equalityArrayLimit. A typed pointer keeps the
// allocation visible to GC. Only insertion may use the spare capacity.
func (s *equalitySet) smallIDs() []uint32 {
	return unsafe.Slice(s.data, s.size)
}

func (s *equalitySet) setSmall(ids []uint32) {
	s.data = unsafe.SliceData(ids)
	s.size, s.capacity = uint8(len(ids)), uint8(cap(ids))
}
func newEqualitySet(id uint32) *equalitySet { return &equalitySet{single: id} }

type equalityIndex[V comparable] struct {
	offsets map[V]uint32
	sets    []equalitySet
	keys    [3]V
	count   uint8
	hint    int // Capacity during insertion; visited source count after final interning.
}

func newEqualityIndex[V comparable](capacity int) equalityIndex[V] {
	return equalityIndex[V]{sets: make([]equalitySet, 0, capacity), hint: capacity}
}
func (i *equalityIndex[V]) get(value V) *equalitySet {
	if i.offsets == nil {
		for index := range int(i.count) {
			if i.keys[index] == value {
				return &i.sets[index]
			}
		}
		return nil
	}
	offset, ok := i.offsets[value]
	if !ok {
		return nil
	}
	return &i.sets[offset]
}

// Keep the first key cheap. Once a second key arrives, grow to the full
// inline key count instead of allocating separate two- and four-slot arrays.
func (i *equalityIndex[V]) appendInline(value V, set equalitySet) {
	if cap(i.sets) == 1 && len(i.sets) == 1 {
		i.sets = slices.Grow(i.sets, len(i.keys)-1)
	}
	i.keys[i.count] = value
	i.count++
	i.sets = append(i.sets, set)
}

func (i *equalityIndex[V]) add(value V, id uint32) { i.addWithBuffers(value, id, nil) }

func (i *equalityIndex[V]) addWithBuffers(value V, id uint32, buffers *equalityBuildBuffers) {
	if set := i.get(value); set != nil {
		set.addWithBuffers(id, buffers)
		return
	}
	if i.offsets == nil && i.count < uint8(len(i.keys)) {
		i.appendInline(value, equalitySet{single: id})
		return
	}
	if i.offsets == nil {
		capacity := i.hint
		if capacity < len(i.keys)+1 {
			capacity = len(i.keys) + 1
		}
		i.offsets = make(map[V]uint32, capacity)
		for index := range int(i.count) {
			i.offsets[i.keys[index]] = uint32(index)
		}
	}
	i.sets = append(i.sets, equalitySet{single: id})
	i.offsets[value] = uint32(len(i.sets) - 1)
	if len(i.sets)%rebuildWindow == 0 && i.hint >= 65536 && buffers != nil {
		shareMatureLists(i.sets, buffers)
	}
}
func (i *equalityIndex[V]) addBitmap(value V, id uint32) {
	if set := i.get(value); set != nil {
		if set.bits == nil {
			bits := roaring.New()
			set.addTo(bits)
			set.bits = bits
			set.setSmall(nil)
		}
		if set.source != 0 {
			set.source, set.class = 0, 0
		}
		set.bits.Add(id)
		return
	}
	i.addSet(value, &equalitySet{bits: roaring.BitmapOf(id)})
}

// addSet publishes a complete posting under an already transformed key.
// Collisions merge into the same equalitySet, just like repeated exact keys.
func (i *equalityIndex[V]) addSet(value V, incoming *equalitySet) {
	if set := i.get(value); set != nil {
		incoming.addToSet(set)
		return
	}
	if i.offsets == nil && i.count < uint8(len(i.keys)) {
		i.appendInline(value, incoming.clone())
		return
	}
	if i.offsets == nil {
		capacity := max(i.hint, len(i.keys)+1)
		i.offsets = make(map[V]uint32, capacity)
		for index := range int(i.count) {
			i.offsets[i.keys[index]] = uint32(index)
		}
	}
	i.sets = append(i.sets, incoming.clone())
	i.offsets[value] = uint32(len(i.sets) - 1)
}

func (s *equalitySet) clone() equalitySet {
	clone := *s
	clone.source, clone.class = 0, 0
	clone.setSmall(slices.Clone(s.smallIDs()))
	if s.bits != nil {
		clone.bits = s.bits.Clone()
	}
	return clone
}

func (i *equalityIndex[V]) visit(visit func(V, *equalitySet)) {
	if i.offsets == nil {
		for index := range int(i.count) {
			visit(i.keys[index], &i.sets[index])
		}
		return
	}
	for key, offset := range i.offsets {
		visit(key, &i.sets[offset])
	}
}

func (s *equalitySet) cardinality() uint64 {
	if s.bits != nil {
		if s.source != 0 {
			return immutableBitmapCardinality(s.bits, s.single)
		}
		return s.bits.GetCardinality()
	}
	if s.data != nil {
		return uint64(s.size)
	}
	return 1
}

func (s *equalitySet) addTo(dst *roaring.Bitmap) {
	if s.bits != nil {
		dst.Or(s.bits)
		return
	}
	if s.data != nil {
		for _, id := range s.smallIDs() {
			dst.Add(id)
		}
		return
	}
	dst.Add(s.single)
}

func (s *equalitySet) addToSet(dst *equalitySet) {
	if dst.bits == nil {
		bits := roaring.New()
		dst.addTo(bits)
		dst.bits = bits
		dst.setSmall(nil)
	}
	if dst.source != 0 {
		dst.source, dst.class = 0, 0
	}
	s.addTo(dst.bits)
}

// intersectEqualitySet keeps immutable bitmap postings on the direct And
// path. Only compact array/singleton postings need a temporary bitmap because
// Roaring cannot intersect a bitmap with those native representations.
func intersectEqualitySet(set *equalitySet, dst *roaring.Bitmap, pool *bitmapPool) {
	if set == nil {
		dst.Clear()
		return
	}
	if set.bits != nil {
		dst.And(set.bits)
		return
	}
	concrete := pool.get()
	set.addTo(concrete)
	dst.And(concrete)
	pool.put(concrete)
}

func (s *equalitySet) contains(id uint32) bool {
	if s.bits != nil {
		return s.bits.Contains(id)
	}
	if s.data != nil {
		_, found := slices.BinarySearch(s.smallIDs(), id)
		return found
	}
	return s.single == id
}

type eqRule[T any, V comparable, K comparable] struct {
	nodeID          nodeID
	wildcardCount   uint32
	get             Getter[T, V]
	wildcard        *roaring.Bitmap
	wildcardSource  physicalSourceID
	wildcardClass   uint32
	codec           equalityCodec[V]
	quantizer       equalityQuantizer
	encode          func(V, equalityQuantizer) K
	coarsen         func(K, equalityQuantizer) K
	less            func(K, K) bool
	firstGeneration func(*eqRule[T, V, K]) (uint64, Rule[T], bool)
	values          equalityIndex[K]
}

func (r *eqRule[T, V, K]) runtimeNodeID() nodeID { return r.nodeID }

func (*eqRule[T, V, K]) inspectionStrategy() string { return "equality" }
func (r *eqRule[T, V, K]) refreshedStreamingDetails(details inspectionDetails) inspectionDetails {
	return r.streamingEqualityDetails(details)
}

func (r *eqRule[T, V, K]) equalityKey(value V) K {
	return r.encode(value, r.quantizer)
}

func (*eqRule[T, V, K]) rule() {}
func (r *eqRule[T, V, K]) canonicalDescriptor() canonicalRuleDescriptor {
	return canonicalRuleDescriptor{representation: canonicalEquality, schema: r}
}
func (r *eqRule[T, V, K]) newState(ids *nodeIDAllocator, hints *buildStatistics) Rule[T] {
	id := ids.allocate()
	state := &eqRule[T, V, K]{
		nodeID: id, get: r.get, codec: r.codec,
		encode: r.encode, coarsen: r.coarsen, less: r.less, firstGeneration: r.firstGeneration,
		wildcard: roaring.New(),
		values:   newEqualityIndex[K](hints.node(id).equalityCapacity()),
	}
	if !ids.reuseEqualityBuffers {
		return state
	}
	if ids.equalityBuffers == nil {
		ids.equalityBuffers = new(equalityBuildBuffers)
	}
	if state.values.hint >= 65536 {
		ids.equalityBuffers.large = true
	}
	rule := &equalityBuildRule[T, V, K]{eqRule: state, buffers: ids.equalityBuffers}
	if hints != nil && hints.uniqueIDs >= 1024 && state.values.hint == 0 {
		r := &prefixBuildRule[T, V, K]{equalityBuildRule: rule,
			prefix: wildcardPrefix{next: rule.buffers.prefixes(), bitmap: state.wildcard}}
		rule.buffers.storage().prefixes = &r.prefix
		return r
	}
	return rule
}
func (*eqRule[T, V, K]) validate(T) error { return nil }
func (r *eqRule[T, V, K]) insert(v T, id uint32) {
	value, ok := r.get(v)
	if !ok {
		r.wildcardCount = 0
		r.wildcard.Add(id)
		return
	}
	r.values.add(r.equalityKey(value), id)
}
func (r *eqRule[T, V, K]) cardinality(v T, _ *bitmapPool) uint64 {
	return r.estimateCardinality(v)
}
func (r *eqRule[T, V, K]) estimateCardinality(v T) uint64 {
	n := immutableBitmapCardinality(r.wildcard, r.wildcardCount)
	if value, ok := r.get(v); ok {
		if set := r.values.get(r.equalityKey(value)); set != nil {
			n += set.cardinality()
		}
	}
	return n
}
func (r *eqRule[T, V, K]) estimateCheapCardinality(v T) uint64 { return r.estimateCardinality(v) }
func (r *eqRule[T, V, K]) lookupCachedBitmap(v T, pool *bitmapPool) (*roaring.Bitmap, bool) {
	return lookupEqualityCachedBitmap(pool, r.nodeID, getOptional(r.get, v))
}
func (r *eqRule[T, V, K]) localQueryKey(v T) (any, uint64) {
	return getOptional(r.get, v), uint64(16 + unsafe.Sizeof(optionalValue[V]{}))
}
func (r *eqRule[T, V, K]) localQueryKeyMatches(v T, key any) bool {
	want, ok := key.(optionalValue[V])
	return ok && want == getOptional(r.get, v)
}
func (r *eqRule[T, V, K]) isCardinalityZero(v T) bool {
	if !r.wildcard.IsEmpty() {
		return false
	}
	value, ok := r.get(v)
	return !ok || r.values.get(r.equalityKey(value)) == nil
}
func (r *eqRule[T, V, K]) matchesID(v T, id uint32) bool {
	if r.wildcard.Contains(id) {
		return true
	}
	value, ok := r.get(v)
	if !ok {
		return false
	}
	set := r.values.get(r.equalityKey(value))
	return set != nil && set.contains(id)
}
func (r *eqRule[T, V, K]) resolveCandidatePosting(v T) (*equalitySet, *roaring.Bitmap) {
	value, present := r.get(v)
	if !present {
		return nil, r.wildcard
	}
	return r.values.get(r.equalityKey(value)), r.wildcard
}

func (*eqRule[T, V, K]) directIDWork() uint64 { return allEqualityDirectIDWork }
func (r *eqRule[T, V, K]) search(v T, dst *roaring.Bitmap, pool *bitmapPool) {
	value := getOptional(r.get, v)
	if pool.local == nil {
		r.addMatches(value, dst)
		return
	}
	cache := equalityCache[V](pool, r.nodeID)
	if bits, found := comparableValueCacheLookup(cache, value); found {
		dst.Or(bits)
		return
	}
	bits := comparableValueCacheReplace(cache, value, pool)
	r.addMatches(value, bits)
	dst.Or(bits)
}

func (r *eqRule[T, V, K]) addMatches(value optionalValue[V], dst *roaring.Bitmap) {
	key := optionalValue[K]{}
	if value.ok {
		key = optionalValue[K]{value: r.equalityKey(value.value), ok: true}
	}
	addEqualityMatches(r.wildcard, &r.values, key, dst)
}
func (r *eqRule[T, V, K]) sharedWildcard() *roaring.Bitmap { return r.wildcard }
func (r *eqRule[T, V, K]) equalityUniverseCardinality() uint64 {
	total := r.wildcard.GetCardinality()
	for i := range r.values.sets {
		total += r.values.sets[i].cardinality()
	}
	return total
}
func (r *eqRule[T, V, K]) concreteMatchCardinality(value T) uint64 {
	concrete, ok := r.get(value)
	if !ok {
		return 0
	}
	set := r.values.get(r.equalityKey(concrete))
	if set == nil {
		return 0
	}
	return set.cardinality()
}
func (r *eqRule[T, V, K]) matchesConcreteID(value T, id uint32) bool {
	concrete, ok := r.get(value)
	if !ok {
		return false
	}
	set := r.values.get(r.equalityKey(concrete))
	return set != nil && set.contains(id)
}
func (r *eqRule[T, V, K]) concreteMatchSet(value T) *equalitySet {
	concrete, ok := r.get(value)
	if !ok {
		return nil
	}
	return r.values.get(r.equalityKey(concrete))
}
func (r *eqRule[T, V, K]) visitEqualityResultBitmaps(visit func(*roaring.Bitmap)) {
	visit(r.wildcard)
	for i := range r.values.sets {
		if bits := r.values.sets[i].bits; bits != nil {
			visit(bits)
		}
	}
}
func (r *eqRule[T, V, K]) lookupEqualityResultComponents(v T) (*roaring.Bitmap, *roaring.Bitmap, bool) {
	value, ok := r.get(v)
	if !ok {
		return r.wildcard, nil, true
	}
	set := r.values.get(r.equalityKey(value))
	posting, deduplicable := equalitySetBitmap(set)
	return r.wildcard, posting, set == nil || deduplicable
}
func (r *eqRule[T, V, K]) lookupEqualityClass(v T) uint32 {
	value, ok := r.get(v)
	if !ok {
		return r.wildcardClass
	}
	if set := r.values.get(r.equalityKey(value)); set != nil {
		return set.class
	}
	return r.wildcardClass
}
func (r *eqRule[T, V, K]) addConcreteMatches(v T, dst *roaring.Bitmap) {
	value, ok := r.get(v)
	if ok {
		if set := r.values.get(r.equalityKey(value)); set != nil {
			set.addTo(dst)
		}
	}
}
func (r *eqRule[T, V, K]) intersectConcreteMatches(v T, dst *roaring.Bitmap, pool *bitmapPool) {
	value, ok := r.get(v)
	if !ok {
		dst.Clear()
		return
	}
	intersectEqualitySet(r.values.get(r.equalityKey(value)), dst, pool)
}
func (*eqRule[T, V, K]) exclude(T, *roaring.Bitmap, *bitmapPool) {}
func (r *eqRule[T, V, K]) optimize(total uint64) Rule[T] {
	if r.wildcard.GetCardinality() == total {
		return newMatchAllRule[T](r.wildcard)
	}
	return r
}
func (r *eqRule[T, V, K]) collectBuildStatistics(stats []nodeBuildStatistics) {
	stats[r.nodeID].equalityValues = equalityObservation(len(r.values.sets))
}
func (r *eqRule[T, V, K]) prepareSearch() {
	r.wildcardCount = encodeImmutableCardinality(r.wildcard.GetCardinality())
	prepareBitmapForSearch(r.wildcard)
	for i := range r.values.sets {
		r.values.sets[i].prepareSearch()
	}
}
func (r *eqRule[T, V, K]) internBitmaps(interner *bitmapInterner) {
	r.wildcardSource = interner.internSource(&r.wildcard)
	if repeatedShortLists(r.values.sets) {
		internShortLists(r.values.sets)
	}
	r.values.hint = 1 // Final interning ends insertion; include the wildcard source.
	for i := range r.values.sets {
		set := &r.values.sets[i]
		set.internBitmaps(interner)
		if set.source != 0 {
			r.values.hint++
		}
	}
}
func (r *eqRule[T, V, K]) equalitySourceCount() int { return r.values.hint }
func (r *eqRule[T, V, K]) visitEqualitySources(visit func(equalitySourcePair)) {
	visit(equalitySourcePair{wildcard: r.wildcardSource})
	for i := range r.values.sets {
		set := r.values.sets[i]
		if set.source != 0 {
			visit(equalitySourcePair{wildcard: r.wildcardSource, posting: set.source})
		}
	}
}
func (r *eqRule[T, V, K]) assignEqualityClasses(classes map[equalitySourcePair]uint32) {
	r.wildcardClass = classes[equalitySourcePair{wildcard: r.wildcardSource}]
	for i := range r.values.sets {
		set := &r.values.sets[i]
		if set.source != 0 {
			set.class = classes[equalitySourcePair{wildcard: r.wildcardSource, posting: set.source}]
		}
	}
}
