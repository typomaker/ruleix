package ruleix

import (
	"cmp"
	"fmt"
	"slices"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestOrderedSmallPostings(t *testing.T) {
	for _, count := range []int{1, 8, 32, 33} {
		for op := OperatorEQ; op <= OperatorGTE; op++ {
			t.Run(fmt.Sprintf("%d/%d", count, op), func(t *testing.T) {
				checkOrderedSmallPostings(t, count, op)
			})
		}
	}
}

func TestOrderedSmallRange(t *testing.T) {
	for _, dir := range []direction{lessThan, greaterThan} {
		for _, inclusive := range []bool{false, true} {
			rule := newOrderedRule(func(v int) (int, bool) { return v, v >= 0 }, cmp.Compare[int], dir, inclusive)
			ix, err := New[int, int](rule).Build(func(yield func(int, int) bool) {
				for id := 0; id < 512; id++ {
					if !yield(id, id) {
						return
					}
				}
				yield(-1, 512)
			})
			require.NoError(t, err)
			r := ix.root.(*orderedRule[int, int])
			for _, q := range []int{-1, 0, 1, 71, 511, 512} {
				bits := roaring.New()
				r.search(q, bits, newBitmapPool())
				want := roaring.New()
				want.Add(512)
				for id := 0; id < 512; id++ {
					if orderedSmallRangeMatches(q, id, dir, inclusive) {
						want.Add(uint32(id))
					}
				}
				require.True(t, want.Equals(bits))
				c := roaring.New()
				c.AddRange(0, 513)
				r.filterCandidates(q, c, newBitmapPool())
				require.True(t, c.Equals(want))
				for _, id := range []uint32{0, 1, 71, 511, 512} {
					require.Equal(t, want.Contains(id), r.matchesID(q, id))
				}
			}
		}
	}
}

func orderedSmallMatches(query, stored int, op Operator) bool {
	switch op {
	case OperatorEQ:
		return query == stored
	case OperatorLT:
		return query < stored
	case OperatorLTE:
		return query <= stored
	case OperatorGT:
		return query > stored
	case OperatorGTE:
		return query >= stored
	default:
		panic("unsupported test operator")
	}
}

func orderedSmallRangeMatches(query, stored int, dir direction, inclusive bool) bool {
	if query < 0 {
		return false
	}
	if query == stored {
		return inclusive
	}
	if dir == greaterThan {
		return query > stored
	}
	return query < stored
}

func checkOrderedSmallPostings(t *testing.T, count int, op Operator) {
	t.Helper()
	rows := make([]orderedSmallFixture, 0)
	ids := []int{}
	for key := 0; key < 320; key++ {
		for n := 0; n < count; n++ {
			rows = append(rows, orderedSmallFixture{key * 2, op})
			ids = append(ids, key*count+n)
		}
	}
	// Repeated external IDs belong to both values, without duplicate output.
	rows = append(rows, orderedSmallFixture{12, op}, orderedSmallFixture{12, op})
	ids = append(ids, 0, 0)
	ix, err := New[orderedSmallFixture, int](orderedSmallSchema(true)).Build(Zip(rows, ids))
	require.NoError(t, err)
	rule := ix.root.(*compareByRule[orderedSmallFixture, int])
	pool := newBitmapPool()
	for _, q := range []int{-1, 0, 1, 12, 13, 320, 638, 639, 1000} {
		query := orderedSmallFixture{q, op}
		want := []int{}
		for i, row := range rows {
			matched := orderedSmallMatches(q, row.value, op)
			if matched {
				want = append(want, ids[i])
			}
		}
		slices.Sort(want)
		want = slices.Compact(want)
		found := [][]int{nil}
		ix.Search([]orderedSmallFixture{query}, found)
		slices.Sort(found[0])
		require.Equal(t, want, append([]int{}, found[0]...))
		bits := roaring.New()
		rule.search(query, bits, pool)
		require.Equal(t, len(want), int(bits.GetCardinality()))
		for _, id := range []uint32{0, 1, 12, 319, uint32(320*count - 1)} {
			require.Equal(t, slices.Contains(want, int(id)), rule.matchesID(query, id))
		}
		candidates := roaring.New()
		candidates.AddRange(0, uint64(320*count))
		rule.filterCandidates(query, candidates, pool)
		require.True(t, bits.Equals(candidates))
		require.GreaterOrEqual(t, rule.estimateCardinality(query), bits.GetCardinality())
	}
}
