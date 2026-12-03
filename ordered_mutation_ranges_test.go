package ruleix

import (
	"cmp"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestOrderedMutationRebuildsOnlyDirtyRanges(t *testing.T) {
	index := newOrderedIndex(cmp.Compare[int])
	model := make(map[uint32]int)
	for value := range 1600 {
		index.insert(value, uint32(value))
		model[uint32(value)] = value
	}
	index.prepareSearch()
	index.prepareRangeSearch()
	require.Len(t, index.rangeBlocks, 3)
	old := index
	oldFirstMembers := old.rangeBlocks[0].bits.ToArray()
	mutateOrderedMetadataForTest(&index, roaring.BitmapOf(100), []orderedAddition[int]{{101, 100}},
		true)
	model[100] = 101
	require.Same(t, &old.rangeBlocks[0], &index.rangeBlocks[0])
	require.Same(t, &old.blockPrefix[0], &index.blockPrefix[0])
	old = index
	mutateOrderedMetadataForTest(&index, roaring.BitmapOf(100), []orderedAddition[int]{{9000, 100}},
		true)
	model[100] = 9000
	require.Len(t, index.blocks, 25)
	require.Len(t, index.rangeBlocks, 3)
	require.NotSame(t, &old.rangeBlocks[0], &index.rangeBlocks[0])
	require.NotSame(t, old.rangeBlocks[0].bits, index.rangeBlocks[0].bits)
	require.Same(t, old.rangeBlocks[1].bits, index.rangeBlocks[1].bits)
	require.NotSame(t, old.rangeBlocks[2].bits, index.rangeBlocks[2].bits)
	require.Equal(t, oldFirstMembers, old.rangeBlocks[0].bits.ToArray())
	for _, group := range index.rangeBlocks {
		first, last := index.blocks[group.first], index.blocks[group.first+orderedRangeBlockSize-1]
		lower, upper := first.items[0].value, last.items[len(last.items)-1].value
		expected := roaring.New()
		for id, value := range model {
			if value >= lower && value <= upper {
				expected.Add(id)
			}
		}
		require.True(t, group.bits.Equals(expected))
		require.True(t, group.bits.GetCopyOnWrite())
	}
	ranges := index.rangeBlocks
	index.prepareSearchWith(&bitmapSearchPreparation{reuse: true, done: make(map[*roaring.Bitmap]struct{})})
	index.prepareRangeSearchWith(&bitmapSearchPreparation{reuse: true, done: make(map[*roaring.Bitmap]struct{})})
	require.Same(t, &ranges[0], &index.rangeBlocks[0])
	// The explicit coarse path rebuilds metadata even when readiness is set.
	prefix := index.blockPrefix
	index.prepareSearch()
	index.prepareRangeSearch()
	require.NotSame(t, &prefix[0], &index.blockPrefix[0])
	require.NotSame(t, ranges[0].bits, index.rangeBlocks[0].bits)
}

func TestOrderedMetadataReadinessDoesNotCertifyBitmapReadiness(t *testing.T) {
	ix, err := New[syncConstraint, int](GreaterOrEqual(syncA, cmp.Compare[int])).Build()
	require.NoError(t, err)
	ids, rows := make([]int, 1024), make([][]syncConstraint, 1024)
	for i := range ids {
		ids[i] = i
		rows[i] = []syncConstraint{{missingA: true}, {a: 1}}
	}
	require.NoError(t, ix.Upsert(ids, rows))
	rule := ix.writeRoot.(*orderedRule[syncConstraint, int])
	require.False(t, rule.index.metadataPrepared)
	require.Empty(t, rule.index.blockPrefix)
	require.Contains(t, ix.sourceFingerprints, rule.index.blocks[0].bits)
	require.False(t, ix.sourceFingerprints[rule.index.blocks[0].bits].prepared)
	_, _, pending, err := ix.planUpsert([]int{0}, [][]syncConstraint{{{a: 1}}})
	require.NoError(t, err)
	pending.prepare(ix.writeRoot)
	pending.prepared[rule]()
	// The private after-image has numeric metadata but runtime COW preparation
	// has not yet run. Its retained source certificate must still be false.
	require.True(t, rule.index.metadataPrepared)
	require.False(t, ix.sourceFingerprints[rule.index.blocks[0].bits].prepared)
	pending.rollback()
	require.False(t, rule.index.metadataPrepared)
	require.NoError(t, ix.Upsert([]int{0}, [][]syncConstraint{{{a: 1}}}))
	require.Equal(t, []uint64{0, 1024}, rule.index.blockPrefix)
	require.True(t, ix.sourceFingerprints[rule.index.blocks[0].bits].prepared)
	results := searchSync(t, ix, []syncConstraint{{a: 1}, {a: -1}})
	require.Len(t, results[0], 1024)
	require.Len(t, results[1], 1023)
	require.NotContains(t, results[1], 0)
}

func TestCompareByPreparesNewAndResizedRangesBeforeCompilation(t *testing.T) {
	ix, err := New[syncConstraint, int](CompareBy(syncA, syncOp, cmp.Compare[int])).Build()
	require.NoError(t, err)
	ids, rows := make([]int, 1600), make([][]syncConstraint, 1600)
	for i := range ids {
		ids[i] = i
		rows[i] = []syncConstraint{{a: i, op: OperatorGTE}}
	}
	rule := ix.writeRoot.(*compareByRule[syncConstraint, int])
	_, _, pending, err := ix.planUpsert(ids, rows)
	require.NoError(t, err)
	pending.prepare(ix.writeRoot)
	pending.prepared[rule]()
	// No runtime Search compilation has run for this private after-image.
	prepared := rule.indexes[OperatorGTE]
	require.True(t, prepared.metadataPrepared)
	require.True(t, prepared.rangesPrepared)
	require.Len(t, prepared.rangeBlocks, 3)
	pending.rollback()
	require.Nil(t, rule.indexes[OperatorGTE])
	require.NoError(t, ix.Upsert(ids, rows))
	oldRanges := rule.indexes[OperatorGTE].rangeBlocks
	require.Len(t, searchSync(t, ix, []syncConstraint{{a: 1024}})[0], 1025)
	extraIDs, extraRows := make([]int, 704), make([][]syncConstraint, 704)
	for i := range extraIDs {
		extraIDs[i] = 1600 + i
		extraRows[i] = []syncConstraint{{a: 1600 + i, op: OperatorGTE}}
	}
	require.NoError(t, ix.Upsert(extraIDs, extraRows))
	current := rule.indexes[OperatorGTE]
	require.Len(t, current.rangeBlocks, 4)
	require.Same(t, oldRanges[0].bits, current.rangeBlocks[0].bits)
	require.Same(t, oldRanges[1].bits, current.rangeBlocks[1].bits)
	require.Len(t, searchSync(t, ix, []syncConstraint{{a: 2000}})[0], 2001)
	checkAttachedInverse(t, ix, ix.values.Len()+1)
}

func TestReusedRangesInvalidateAccountingAfterEqualBitmapRebinding(t *testing.T) {
	index := newOrderedIndex(cmp.Compare[int])
	for value := range 1600 {
		for id := range uint32(64) {
			index.insertWithDuplicateCheck(value, id, true)
		}
	}
	index.prepareSearch()
	index.prepareRangeSearch()
	before := orderedQuantizedBuildAccounting(&index)
	ranges := index.rangeBlocks
	// Model a runtime binding to an equal, smaller physical representation.
	item := *index.blocks[0].items[0]
	item.bits = snapshotPosting(item.bits)
	item.bits.RunOptimize()
	index.blocks[0].items[0] = &item
	control := index
	control.accountingValid = false
	expected := orderedQuantizedBuildAccounting(&control)
	require.Less(t, expected.memory, before.memory)
	index.prepareRangeSearchWith(&bitmapSearchPreparation{reuse: true})
	require.Same(t, &ranges[0], &index.rangeBlocks[0])
	require.Equal(t, expected, orderedQuantizedBuildAccounting(&index))
}

func TestHiddenCompareByDoesNotRetainUnusedRangeMetadata(t *testing.T) {
	ix, err := New[syncConstraint, int](CompareBy(syncA, syncOp, cmp.Compare[int])).Build()
	require.NoError(t, err)
	ids, rows := make([]int, 1600), make([][]syncConstraint, 1600)
	for i := range ids {
		ids[i] = i
		rows[i] = []syncConstraint{{missingA: true}, {a: i, op: OperatorGTE}}
	}
	require.NoError(t, ix.Upsert(ids, rows))
	rule := ix.writeRoot.(*compareByRule[syncConstraint, int])
	index := rule.indexes[OperatorGTE]
	require.False(t, index.metadataPrepared)
	require.False(t, index.rangesPrepared)
	require.Nil(t, index.blockPrefix)
	require.Nil(t, index.rangeBlocks)
	require.NoError(t, ix.Upsert([]int{0}, [][]syncConstraint{{{a: 0, op: OperatorGTE}}}))
	index = rule.indexes[OperatorGTE]
	require.True(t, index.metadataPrepared)
	require.True(t, index.rangesPrepared)
	require.Len(t, index.rangeBlocks, 3)
	result := searchSync(t, ix, []syncConstraint{{a: -1}, {a: 1599}})
	require.Len(t, result[0], 1599)
	require.NotContains(t, result[0], 0)
	require.Len(t, result[1], 1600)
}

func TestHiddenCompareByRangeMetadataRevivesAfterSlotCompaction(t *testing.T) {
	ix, err := New[syncConstraint, int](CompareBy(syncA, syncOp, cmp.Compare[int])).Build()
	require.NoError(t, err)
	ids, rows := make([]int, 1600), make([][]syncConstraint, 1600)
	for i := range ids {
		ids[i] = i
		rows[i] = []syncConstraint{{missingA: true}, {a: i, op: OperatorGTE}}
	}
	require.NoError(t, ix.Upsert(ids, rows))
	many := []syncConstraint{{missingA: true}}
	for value := range 1600 {
		many = append(many, syncConstraint{a: value, op: OperatorGTE})
	}
	require.NoError(t, ix.Upsert([]int{1599}, [][]syncConstraint{many}))
	require.NoError(t, ix.Upsert(ids[:1599], make([][]syncConstraint, 1599)))
	require.Equal(t, 1, ix.values.Len())
	rule := ix.writeRoot.(*compareByRule[syncConstraint, int])
	index := rule.indexes[OperatorGTE]
	require.False(t, index.metadataPrepared)
	require.False(t, index.rangesPrepared)
	require.Nil(t, index.blockPrefix)
	require.Nil(t, index.rangeBlocks)
	require.NoError(t, ix.Upsert([]int{1599}, [][]syncConstraint{many[1:]}))
	index = rule.indexes[OperatorGTE]
	require.True(t, index.metadataPrepared)
	require.True(t, index.rangesPrepared)
	require.Len(t, index.rangeBlocks, 3)
	result := searchSync(t, ix, []syncConstraint{{a: -1}, {a: 0}})
	require.Empty(t, result[0])
	require.Equal(t, []int{1599}, result[1])
	checkAttachedInverse(t, ix, 2)
}
