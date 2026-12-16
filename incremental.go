package ruleix

import (
	"errors"
	"fmt"
	"iter"
	"math"
)

var errBuildComplete = errors.New("ruleix: build already completed")

// Builder assembles one immutable index. Obtain it from Schema.NewBuilder.
// Do not copy a Builder or use it concurrently. The first error is permanent.
type Builder[C any, ID comparable] struct {
	schema              *Schema[C, ID]
	ids                 *nodeIDAllocator
	state               Rule[C]
	options             buildOptions
	values              []ID
	table               *rebuildIDs
	internalIDs         map[ID]uint32
	reservation, growAt int
	entries             int
	streaming           bool
	hasMemoryLimit      bool
	accountingErr       error
	err                 error
}

// NewBuilder starts an independent build using the latest successful hints.
// Multiple builders may be interleaved. Synchronize concurrent use of the
// same schema, including finalization. Add and Build report setup errors.
// An unfinished builder can be discarded without publishing any changes.
func (s *Schema[C, ID]) NewBuilder(options ...BuilderOption) *Builder[C, ID] {
	opts := defaultBuildOptions()
	for _, option := range options {
		if option == nil {
			return &Builder[C, ID]{err: errors.New("ruleix: nil builder option")}
		}
		if err := option.applyBuilder(&opts); err != nil {
			return &Builder[C, ID]{err: err}
		}
	}
	b := newBuilder[C, ID](s.schema, &s.hints, opts)
	b.schema = s
	return b
}

func newBuilder[C any, ID comparable](schema Rule[C], hints *buildStatistics, options buildOptions) *Builder[C, ID] {
	ids := &nodeIDAllocator{reuseEqualityBuffers: true}
	sizes := hints.forRows(options.expected)
	state := schema.newState(ids, &sizes)
	if err := validateLossyPolicies(state, "Lossy"); err != nil {
		return &Builder[C, ID]{err: err}
	}
	_, _, hasMemoryLimit, accountingErr := lossyBuildPressure(state)
	for p := ids.equalityBuffers.prefixes(); p != nil; p = p.next {
		p.enabled = !hasMemoryLimit && accountingErr == nil
	}
	if e := ids.equalityBuffers; e != nil && (sizes.expected == 0 || sizes.forecast != 0) {
		e.sampleRows = -1
	}
	uniqueIDCapacity := sizes.idCapacity()
	reservation := 0
	if uniqueIDCapacity > 4096 || uniqueIDCapacity > 256 && sizes.expected != 0 && sizes.forecast == 0 {
		reservation = uniqueIDCapacity
		uniqueIDCapacity = 0
	}
	values := make([]ID, 0, uniqueIDCapacity)
	internalIDs := make(map[ID]uint32, uniqueIDCapacity)

	return &Builder[C, ID]{
		ids: ids, state: state, options: options,
		reservation: reservation, growAt: nextPromotion(reservation, nil),
		values: values, internalIDs: internalIDs,
		hasMemoryLimit: hasMemoryLimit, accountingErr: accountingErr,
	}
}

func (b *Builder[C, ID]) consume(entries iter.Seq2[C, ID]) {
	if b.err != nil {
		return
	}
	entries(func(c C, id ID) bool { return b.Add(c, id) == nil })
}

func (b *Builder[C, ID]) fail(err error) error {
	// Release temporary lookup tables even if the caller keeps the builder.
	*b = Builder[C, ID]{err: err}
	return err
}

// Add indexes one constraint immediately. Repeated IDs are allowed.
// A validation error includes the zero-based entry number in this builder.
func (b *Builder[C, ID]) Add(constraint C, id ID) error {
	if b.err != nil {
		return b.err
	}
	if uint64(len(b.values)) > math.MaxUint32 {
		return b.fail(fmt.Errorf("ruleix: at most 2^32 rules are supported"))
	}
	if err := b.state.validate(constraint); err != nil {
		return b.fail(fmt.Errorf("ruleix: entry %d: %w", b.entries, err))
	}
	n := len(b.values)
	if n == b.growAt {
		b.growIDs()
		b.growAt = nextPromotion(b.reservation, b.table)
	}
	var internalID uint32
	var exists bool
	if b.table == nil {
		internalID, exists = b.internalIDs[id]
		if !exists {
			internalID = uint32(len(b.values))
			b.internalIDs[id] = internalID
		}
	} else {
		internalID, exists = resolveID(b.table, b.internalIDs, b.values, id)
	}
	if !exists {
		if n >= 65536 && n == cap(b.values) {
			b.values = resizeBuffer(b.values, n*2)
		}
		b.values = append(b.values, id)
	}
	if e := b.ids.equalityBuffers; e != nil && e.sampleRows >= 0 {
		e.sampleRows = b.entries + 1
	}
	b.ids.repeatedID = exists
	b.state.insert(constraint, internalID)
	b.entries++
	if shouldCheckBuildPressure(b.options, b.entries) {
		var err error
		b.state, b.streaming, err = applyBuildPressure(b.state, b.streaming, b.options.observeWorkingUsage)
		if err != nil {
			return b.fail(err)
		}
	}
	return nil
}

// Build finalizes the index, including an empty one, and publishes hints
// only on success. Further calls to Add or Build return an error.
func (b *Builder[C, ID]) Build() (*Index[C, ID], error) {
	if b.err != nil {
		return nil, b.err
	}
	ix, stats, err := b.finish(true)
	if err != nil {
		return nil, b.fail(err)
	}
	stats.update(&b.schema.hints)
	b.schema.hints = stats
	*b = Builder[C, ID]{err: errBuildComplete}
	return ix, nil
}
