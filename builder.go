package ruleix

import (
	"github.com/RoaringBitmap/roaring/v2"
	"sync"
	"sync/atomic"
)

// Builder creates independent mutable indexes from a shared rule schema.
type Builder[C any, ID comparable] struct {
	schema Rule[C]
}

// Index maps query values to the unique IDs of all matching stored constraints.
// Search, Upsert, and Sync are safe for concurrent use.
type Index[C any, ID comparable] struct {
	root               Rule[C]
	observedRoot       Rule[C]
	rootMetrics        *inspectorRuntime
	values             versionedVector[ID]
	pool               *bitmapPool
	nodes              int
	exclusions         []exclusionRule[C]
	observedExclusions []exclusionRule[C]
	locals             sync.Pool
	observedLocals     sync.Pool
	localTelemetry     atomic.Uint64
	readOwner          *Index[C, ID]
	published          atomic.Pointer[Index[C, ID]]
	localInspectors    [][]*inspectorRuntime
	mu                 sync.RWMutex
	mutable            bool
	writeRoot          Rule[C]
	live               *roaring.Bitmap
	touched            *roaring.Bitmap
	trackEntries       bool
	syncedGeneration   uint64
	counts             []uint32
	entryCount         int
	slots              map[ID]uint32
	postingOwners      map[postingOwnerKey]*postingComponent
	inverseColumns     map[postingOwnerKey]membershipColumn
	sourceFingerprints map[*roaring.Bitmap]bitmapSourceState
	writers            sync.Mutex
	sourceRegistry     *bitmapSourceRegistry
	directEquality     directEqualitySource[C]
	readValues         searchValues[ID]
	stableIDs          bool
}

// localContext keeps per-node cached results for one batch.
// It must not be used concurrently by multiple goroutines.
type localContext[C any, ID comparable] struct {
	index    *Index[C, ID]
	pool     *bitmapPool
	closed   bool
	observed bool
}

// New constructs a Builder from a strongly typed rule schema. New panics when
// schema is nil.
func New[C any, ID comparable](schema Rule[C]) *Builder[C, ID] {
	if schema == nil {
		panic("ruleix: nil schema")
	}
	return &Builder[C, ID]{schema: schema}
}

// Build validates the schema and creates an empty, concurrently searchable index.
// Independent calls do not share mutable index data.
func (b *Builder[C, ID]) Build() (*Index[C, ID], error) {
	ids := &nodeIDAllocator{mutable: true}
	state := b.schema.newState(ids, nil)
	if err := validateLossyPolicies(state, "Lossy"); err != nil {
		return nil, err
	}
	ix := &Index[C, ID]{root: state, mutable: true, values: newIndexValues[ID](), stableIDs: canReuseIDValue[ID](),
		live: roaring.New(), touched: roaring.New(), slots: make(map[ID]uint32)}
	_, _, hasLimit, accountingErr := lossyBuildPressure(state)
	_, _, err := finishIndex(ix, ids, buildStatistics{}, false, hasLimit, accountingErr,
		buildOptions{compilePhysicalAliases: true, compileStrictAntonyms: true})
	if err != nil {
		return nil, err
	}
	ix.trackEntries = hasMutableInspector(ix.writeRoot)
	ix.published.Store(ix.captureReadView())
	return ix, nil
}
