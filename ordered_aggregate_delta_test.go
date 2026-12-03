package ruleix

import (
	"cmp"
	"math/rand/v2"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

// Exercise aggregate deltas against an independent value -> ID membership
// model, including repeated IDs across keys, changed block boundaries and undo.
func TestOrderedAggregateDeltaAgainstMembershipModel(t *testing.T) {
	index := newOrderedIndex(cmp.Compare[int])
	model := make(map[int]map[uint32]bool)
	add := func(value int, id uint32) {
		if model[value] == nil {
			model[value] = make(map[uint32]bool)
		}
		model[value][id] = true
	}
	for id := range uint32(400) {
		for _, value := range []int{int(id), int(id) + 150} {
			index.insertWithDuplicateCheck(value, id, true)
			add(value, id)
		}
	}
	index.prepareSearch()
	rng := rand.New(rand.NewPCG(1234, 9876))
	for step := range 80 {
		removed := roaring.BitmapOf(uint32(rng.IntN(450)), uint32(rng.IntN(450)))
		additions := []orderedAddition[int]{
			{rng.IntN(750) - 100, uint32(rng.IntN(450))},
			{rng.IntN(750) - 100, uint32(rng.IntN(450))},
		}
		// Retain every published payload: detached preparation must not alter it.
		sources := make(map[*roaring.Bitmap][]uint32)
		for _, block := range index.blocks {
			sources[block.bits] = block.bits.ToArray()
			for _, item := range block.items {
				sources[item.bits] = item.bits.ToArray()
			}
		}
		undo := mutateOrdered(&index, removed, additions, lessThan, false)
		for source, members := range sources {
			require.Equal(t, members, source.ToArray())
		}
		if step%5 == 0 {
			undo()
		} else {
			applyOrderedAggregateModel(model, removed)
			for _, entry := range additions {
				add(entry.value, entry.id)
			}
		}
		assertOrderedAggregateModel(t, &index, model, step)
		index.prepareSearch()
	}
}

func assertOrderedAggregateModel(t *testing.T, index *orderedIndex[int], model map[int]map[uint32]bool, step int) {
	t.Helper()
	seen := make(map[int]bool)
	for _, block := range index.blocks {
		expectedAggregate := roaring.New()
		for _, item := range block.items {
			require.False(t, seen[item.value])
			seen[item.value] = true
			expected := roaring.New()
			for id := range model[item.value] {
				expected.Add(id)
			}
			require.True(t, expected.Equals(item.bits), "step %d key %d", step, item.value)
			expectedAggregate.Or(expected)
		}
		require.True(t, expectedAggregate.Equals(block.bits), "step %d aggregate", step)
	}
	require.Len(t, seen, len(model))
}

func applyOrderedAggregateModel(model map[int]map[uint32]bool, removed *roaring.Bitmap) {
	for value, ids := range model {
		for id := range ids {
			if removed.Contains(id) {
				delete(ids, id)
			}
		}
		if len(ids) == 0 {
			delete(model, value)
		}
	}
}

func TestOrderedAggregateDeltaRemovalShapes(t *testing.T) {
	for _, shape := range []string{"coalesce", "single", "empty"} {
		t.Run(shape, func(t *testing.T) {
			index := newOrderedIndex(cmp.Compare[int])
			model := make(map[int]map[uint32]bool)
			removed := roaring.BitmapOf(999)
			for value := range 256 {
				id := uint32(value)
				index.insertWithDuplicateCheck(value, id, true)
				index.insertWithDuplicateCheck(value, 999, true)
				model[value] = map[uint32]bool{id: true, 999: true}
				keep := shape == "coalesce" && value%64 < 16 || shape == "single" && value == 255
				if !keep {
					removed.Add(id)
				}
			}
			index.prepareSearch()
			before := index.blocks[0].bits.ToArray()
			source := index.blocks[0].bits
			undo := mutateOrdered(&index, removed, nil, lessThan, false)
			applyOrderedAggregateModel(model, removed)
			assertOrderedAggregateModel(t, &index, model, 0)
			if shape == "empty" {
				require.Empty(t, index.blocks)
			} else {
				require.Len(t, index.blocks, 1)
			}
			require.Equal(t, before, source.ToArray())
			undo()
			require.Equal(t, before, index.blocks[0].bits.ToArray())
			require.Len(t, index.blocks, 3)
		})
	}
}
