package ruleix

import (
	"cmp"
	"reflect"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

// The root flag alone does not prove that newly inserted containers were
// sealed. Inspect the pinned Roaring version's actual per-container markers.
func requirePreparedPosting(t *testing.T, bits *roaring.Bitmap) {
	t.Helper()
	require.NotNil(t, bits)
	require.True(t, bits.GetCopyOnWrite())
	flags := reflect.ValueOf(bits).Elem().FieldByName("highlowcontainer").FieldByName("needCopyOnWrite")
	require.True(t, flags.IsValid())
	for n := range flags.Len() {
		require.True(t, flags.Index(n).Bool(), "unsealed container %d", n)
	}
}

func TestPrivateWildcardAndEqualityImagesArePreparedBeforeApply(t *testing.T) {
	preparePrivatePosting(nil)
	wildcard := snapshotPostingFixture()
	prepareBitmapForSearch(wildcard)
	old := wildcard
	install := prepareWildcardMutation(&wildcard, roaring.BitmapOf(0), []uint32{900000}, func(bits *roaring.Bitmap) {
		requirePreparedPosting(t, bits)
	})
	undo := install()
	requirePreparedPosting(t, wildcard)
	require.True(t, old.Contains(0))
	require.False(t, old.Contains(900000))
	undo()
	require.Same(t, old, wildcard)

	for _, numeric := range []bool{false, true} {
		index := newEqualityIndex[int](0)
		for n := range uint32(40) {
			index.add(1, n)
		}
		old := index.readonly()
		var selected map[uint32]struct{}
		if numeric {
			selected = map[uint32]struct{}{0: {}}
		}
		plan := planSelectedEqualityMutation(&index, roaring.BitmapOf(0),
			map[int][]uint32{1: {900000}}, []int{1}, selected)
		require.Len(t, plan.entries, 1)
		requirePreparedPosting(t, plan.entries[0].after.bits)
		plan.apply()
		requirePreparedPosting(t, index.get(1).bits)
		require.False(t, old.get(1).contains(900000))
	}
}

func TestPrivateOrderedRemovalInsertionSplitsAndCoalescingArePrepared(t *testing.T) {
	index := newOrderedIndex(cmp.Compare[int])
	for key := range 300 {
		for member := range 4 {
			index.insert(key, uint32(key*64+member))
		}
	}
	index.prepareSearch()
	old := index
	removed := roaring.New()
	removed.AddRange(0, 7000)
	var added []orderedAddition[int]
	for n := range 180 {
		added = append(added, orderedAddition[int]{value: n - 200, id: uint32(200000 + n)})
	}
	added = append(added, orderedAddition[int]{value: 250, id: 900000})
	undo := mutateOrdered(&index, removed, added, greaterThan, false)
	for _, block := range index.blocks {
		requirePreparedPosting(t, block.bits)
		for _, item := range block.items {
			requirePreparedPosting(t, item.bits)
		}
	}
	require.True(t, index.exact(250).Contains(900000))
	require.False(t, old.exact(250).Contains(900000))
	require.True(t, old.exact(0).Contains(0))
	undo()
	require.True(t, index.exact(0).Contains(0))
}
