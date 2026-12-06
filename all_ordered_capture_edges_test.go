package ruleix

import (
	"cmp"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestOrderedCaptureBitmapAndNativeBounds(t *testing.T) {
	type row = orderedCaptureRow[[0]uint64]
	constructors := []func(Getter[row, int], Compare[int]) Rule[row]{
		Less[row, int], LessOrEqual[row, int], Greater[row, int], GreaterOrEqual[row, int],
	}
	for _, kind := range []string{"native", "bitmap"} {
		rows, ids := orderedCaptureRows[[0]uint64](kind, "hit", 8)
		for _, constructor := range constructors {
			reads := 0
			get := func(v row) (int, bool) { reads++; return v.value, v.present }
			index, err := New[row, int](constructor(get, cmp.Compare[int])).Build(Zip(rows, ids))
			require.NoError(t, err)
			rule := unwrapExecutionRule(index.root).(*orderedRule[row, int])
			var candidates [2 * allCandidateScanLimit]uint32
			copy(candidates[:], []uint32{0, 1, 7, 31, 32, 63, 64, 65, 127, 128, 511, 512, 513, 1000, 1022, 1023})
			for _, value := range []int{-1, 0, 1, 15, 31, 32, 63, 64, 512, 1024} {
				query := row{value: value, present: true}
				var expected uint64
				for slot, id := range candidates {
					if rule.matchesID(query, id) {
						expected |= uint64(1) << slot
					}
				}
				reads = 0
				require.Equal(t, expected, rule.filterOrderedCandidates(query, candidates, 65535))
				require.Equal(t, 1, reads)
			}
		}
	}
}

func TestOrderedCaptureEmptyIndexAndWildcardMask(t *testing.T) {
	type row = orderedCaptureRow[[0]uint64]
	reads := 0
	get := func(v row) (int, bool) { reads++; return v.value, v.present }
	rule := newOrderedRule(get, cmp.Compare[int], greaterThan, true)
	// Runtime ordered states have an initialized wildcard bitmap, even empty.
	rule.wildcard = roaring.New()
	var ids [2 * allCandidateScanLimit]uint32
	ids[0], ids[1] = 0, 1
	require.Zero(t, rule.filterOrderedCandidates(row{value: 1, present: true}, ids, 3))
	require.Equal(t, 1, reads)
	rule.wildcard.AddMany([]uint32{0, 1})
	reads = 0
	require.Equal(t, uint64(3), rule.filterOrderedCandidates(row{}, ids, 3))
	require.Zero(t, reads)
	rule.wildcard.Remove(1)
	reads = 0
	require.Zero(t, rule.filterOrderedCandidates(row{value: -1, present: true}, ids, 2))
	require.Equal(t, 1, reads)
}

func TestOrderedCaptureDeferredNativeTail(t *testing.T) {
	type row = orderedCaptureRow[[0]uint64]
	rows, ids := orderedCaptureRows[[0]uint64]("native", "hit", 8)
	for i := range rows {
		rows[i].gate = i
		if i < 8 {
			rows[i].gate = 0
		}
	}
	reads := 0
	get := func(v row) (int, bool) { reads++; return v.value, v.present }
	children := []Rule[row]{
		GreaterOrEqual(get, cmp.Compare[int]),
		Include(func(v row) (int, bool) { return v.group, true }),
	}
	for _, prime := range []int{2, 3, 5, 7, 11, 13, 17} {
		children = append(children, Include(func(v row) (int, bool) { return v.gate % prime, true }))
	}
	index, err := New[row, int](All(children...)).Build(Zip(rows, ids))
	require.NoError(t, err)
	root := index.root.(*allRule[row])
	query := row{group: 1, value: 2000, present: true}
	context := index.batchContext(1)
	ranked := make([]rankedBitmap, len(root.children))
	require.True(t, root.rankChildren(query, context.pool, ranked))
	require.True(t, ranked[0].isDeferred())
	context.close()
	reads = 0
	found := [][]int{{-7}}
	require.True(t, index.Search([]row{query}, found))
	require.Equal(t, append([]int{-7}, ids[:8]...), found[0])
	require.Equal(t, 1, reads)
	// The first deferred equality rejects every candidate before the ordered tail.
	query.gate = 1
	reads = 0
	found[0] = found[0][:1]
	require.False(t, index.Search([]row{query}, found))
	require.Equal(t, []int{-7}, found[0])
	require.Zero(t, reads)
}
