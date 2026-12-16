package ruleix

import (
	"math"
	"slices"
	"sync"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestIntersectionSlots(t *testing.T) {
	for _, n := range []int{64, 127, 1447, 65540} {
		for _, k := range []int{1, 3, 7, 8, 31, 32, 33, 63, 64} {
			for _, run := range []bool{false, true} {
				f := makeIntersection(n, k, n/2, run, 7919)
				checkIntersectionSlots(t, f, n, k)
			}
		}
	}
}

func checkIntersectionSlots(t *testing.T, f intersectionFixture, n, k int) {
	t.Helper()
	for _, mode := range []intersectionMode{intersectionArray, intersectionContains, intersectionAnd,
		intersectionDense, intersectionBits, intersectionAdaptiveDense, intersectionAdaptiveArray} {
		s := f.posting(mode, n)
		for _, active := range []uint64{0, 1, 0x8080444000001111, 0x5555555555555555, math.MaxUint64} {
			f.active = active & batchAllBits(k)
			require.Equal(t, f.expected(), s.intersectSlots(f.ids, f.active), "n=%d k=%d mode=%d", n, k, mode)
		}
		for _, id := range f.ids {
			require.Equal(t, f.right.Contains(id), s.contains(id))
		}
		require.False(t, s.contains(uint32(n+128)))
	}
}

func TestIntersectionPrefix(t *testing.T) {
	f := makeIntersection(4096, 1024, 1800, false, 11)
	a := &equalitySet{bits: roaring.BitmapOf(f.ids...)}
	b := f.posting(intersectionAnd, 4096)
	var out wideWords
	require.False(t, intersectPrefix(a, nil, f.ids, out[:]))
	require.True(t, intersectPrefix(a, b, f.ids, out[:]))
	for i, id := range f.ids {
		require.Equal(t, f.right.Contains(id), out[i/64]&(1<<(i&63)) != 0)
	}
}

func TestIntersectionWindow(t *testing.T) {
	for offset := range 32 {
		for k := 8; k <= 64; k++ {
			f := makeIntersection(k+offset, k, (k+offset)/2, true, 11)
			for i := range f.ids {
				f.ids[i] = uint32(i + offset)
			}
			s := f.posting(intersectionBits, k+offset)
			require.Equal(t, f.expected(), s.intersectSlots(f.ids, f.active))
		}
	}
}

func TestIntersectionStorage(t *testing.T) {
	require.False(t, preferMerge(intersectionContains, 64, math.MaxUint64))
	require.True(t, preferMerge(intersectionArray, 1, 1))
	require.True(t, preferMerge(intersectionAuto, 4, 15))
	var short equalitySet
	short.setSmall([]uint32{1, 2, 4})
	require.Equal(t, uint64(10), short.intersectSlots([]uint32{0, 1, 3, 4}, 15))
	require.Equal(t, uint64(2), short.intersectSlots([]uint32{0, 1, 3, 4}, 3))
	f := makeIntersection(65536, 64, 64, false, 11)
	s := &equalitySet{bits: f.right}
	require.Equal(t, 20, s.prepareProjection(intersectionArray, 65536, 20))
	require.Equal(t, 20, s.prepareProjection(intersectionDense, 65536, 20))
	require.Nil(t, s.data)
	require.Equal(t, 740, s.prepareProjection(intersectionAuto, 65536, 1000))
	require.Equal(t, intersectionAdaptiveArray, intersectionMode(s.capacity))
	require.Equal(t, f.expected(), s.intersectSlots(f.ids, f.active))
	large := &equalitySet{bits: roaring.New()}
	large.bits.AddRange(0, 1024)
	require.Equal(t, 999, large.prepareProjection(intersectionAuto, 65536, 999))
	data := []equalitySet{{bits: f.right, source: 1}, {bits: f.right, source: 1}}
	p := intersectionPlan{n: 65536, budget: 1000, mode: intersectionArray}
	p.prepareSets(data, 0)
	require.Equal(t, 740, p.budget)
	require.Same(t, data[0].data, data[1].data)
	require.Equal(t, 0, intersectionBudget(&allRule[wideRow]{children: []Rule[wideRow]{wideSchema("G")}}, 128))
}

func TestIntersectionPublic(t *testing.T) {
	rows := make([]wideRow, 1027)
	ids := make([]int, len(rows))
	for i := range rows {
		rows[i] = wideRow{gate: i % 4, tag: i % 3, from: i % 10, until: 20 + i%10, point: GeoPoint{48, 10}}
		ids[i] = len(rows) - i
	}
	schema := All(wideSchema("EBG"), Include(func(wideRow) (int, bool) { return 1, true }))
	ix, err := New[wideRow, int](schema).Build(Zip(rows, ids))
	require.NoError(t, err)
	root := ix.root.(*allRule[wideRow])
	checkIntersectionPlan(t, root)
	q := slices.Clone(rows[:257])
	want := make([][]int, len(q))
	for i := range q {
		q[i].from, q[i].until = 12, 12
		for j, row := range rows {
			if row.gate == q[i].gate && row.tag == q[i].tag {
				want[i] = append(want[i], ids[j])
			}
		}
	}
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, w := range []int{1, 4, 5, 16, 64, 100, 128, 257} {
				dst := make([][]int, w)
				if !ix.Search(q[:w], dst) || !slices.EqualFunc(dst, want[:w], slices.Equal[[]int]) {
					t.Errorf("wrong output for width %d", w)
				}
			}
		}()
	}
	wg.Wait()
}

func checkIntersectionPlan(t *testing.T, root *allRule[wideRow]) {
	t.Helper()
	var dense, full bool
	for _, c := range root.children {
		if src, ok := c.(groupSource); ok {
			for _, s := range src.groupSets() {
				dense = dense || intersectionMode(s.capacity) == intersectionAdaptiveDense
				if intersectionMode(s.capacity) == intersectionFull {
					full = true
					require.True(t, s.contains(1))
					require.False(t, s.contains(1027))
				}
			}
		}
	}
	if defaultIntersection == intersectionAuto {
		require.True(t, full && dense)
	}
}

func TestIntersectionAllModes(t *testing.T) {
	for _, mode := range []intersectionMode{intersectionCurrent, intersectionArray, intersectionContains, intersectionAnd,
		intersectionDense, intersectionBits, intersectionAuto} {
		ix, groups := wideFixture(t, "EG", 128, 50, 11)
		root := ix.root.(*allRule[wideRow])
		q := wideCell{shape: "EG", k: 128, w: 100, g: 4, pct: 50}.queries(groups, 11)
		want := make([][]int, len(q))
		wideDirect(root, ix, q, want)
		root.prepareIntersections(len(ix.values), mode)
		got := make([][]int, len(q))
		require.True(t, ix.Search(q, got))
		require.Equal(t, want, got)
	}
}

func TestIntersectionIdentity(t *testing.T) {
	full := roaring.New()
	full.AddRange(0, 2048)
	full.RunOptimize()
	first := roaring.BitmapOf(2, 1031, 2001)
	pool := newBitmapPool()
	pool.fullPostingSize = 2048
	require.True(t, pool.isFullPosting(full))
	require.False(t, pool.isFullPosting(first))
	values := make([]int, 2048)
	for i := range values {
		values[i] = i
	}
	for _, size := range []int{2, 8, 9} {
		ops := make([]rankedBitmap, size)
		ops[0].bits = first
		for i := range ops[1:] {
			ops[i+1].bits = full
		}
		require.Equal(t, []int{2, 1031, 2001}, appendBitmapAllMatches(ops, nil, values, pool, nil))
		ops[len(ops)-1].bits = roaring.BitmapOf(2, 2001)
		require.Equal(t, []int{2, 2001}, appendBitmapAllMatches(ops, nil, values, pool, nil))
	}
	dst := first.Clone()
	intersectEqualitySet(&equalitySet{bits: full, capacity: uint8(intersectionFull)}, dst, pool)
	require.True(t, dst.Equals(first))
}

func TestIntersectionWildcardAndPartialMask(t *testing.T) {
	f := makeIntersection(4096, 64, 144, false, 11)
	wild := uint64(0x0201000000000005)
	const live = uint64(0x8421842184218421)
	for _, m := range []intersectionMode{intersectionArray, intersectionContains, intersectionAnd,
		intersectionDense, intersectionBits, intersectionAdaptiveDense, intersectionAdaptiveArray} {
		s := f.posting(m, 4096)
		require.Equal(t, f.expected()|wild, batchEqualityMask(s, f.ids, wild))
		g := &preparedGroup{columns: []groupColumn{{wild: []uint64{wild}}}}
		require.Equal(t, live&(wild|f.expected()), g.filter(&wideCheck{set: s}, 0, 0, f.ids, live))
	}
}

func TestIntersectionPlanningBounds(t *testing.T) {
	r := &allRule[wideRow]{}
	require.False(t, r.prepareIntersections(127, intersectionAuto))
	require.False(t, r.prepareIntersections(4096, intersectionAuto))
	require.False(t, r.prepareIntersections(4096, intersectionCurrent))
	s := &equalitySet{bits: roaring.New()}
	s.bits.AddRange(0, 128)
	require.Equal(t, 0, s.prepareProjection(intersectionAuto, 4096, 516))
	require.Equal(t, intersectionAdaptiveArray, intersectionMode(s.capacity))
	require.Equal(t, uint64(1), s.intersectSlots([]uint32{127, 128}, 3))
	s = &equalitySet{bits: roaring.New()}
	s.bits.AddRange(0, 256)
	require.Equal(t, 0, s.prepareProjection(intersectionAuto, 4096, 516))
	require.Equal(t, intersectionAdaptiveDense, intersectionMode(s.capacity))
	require.Equal(t, uint64(1), s.intersectSlots([]uint32{255, 256}, 3))
}

func TestIntersectionFullFallback(t *testing.T) {
	for _, shape := range []string{"E", "EG"} {
		t.Run(shape, func(t *testing.T) { checkFullFallback(t, shape) })
	}
}

func checkFullFallback(t *testing.T, shape string) {
	t.Helper()
	ix, groups := wideFixture(t, shape, 1024, 100, 11)
	q := wideCell{shape: shape, k: 1024, w: 5, g: 1, pct: 100}.queries(groups, 11)
	want, got := make([][]int, len(q)), make([][]int, len(q))
	wideDirect(ix.root.(*allRule[wideRow]), ix, q, want)
	for range 3 {
		require.True(t, ix.Search(q, got))
		require.Equal(t, want, got)
		clear(got)
	}
	if defaultIntersection == intersectionAuto {
		local := ix.batchContext(len(q))
		defer local.close()
		require.Equal(t, uint32(len(ix.values)), local.pool.fullPostingSize)
	}
}

func TestFullPostingDoesNotTriggerDirectValidation(t *testing.T) {
	const n = 150006
	full, first, even := roaring.New(), roaring.New(), roaring.New()
	full.AddRange(0, n)
	full.RunOptimize()
	first.AddRange(0, 32)
	for id := uint32(0); id < n; id += 2 {
		even.Add(id)
	}
	r := &allRule[int]{
		children:          []Rule[int]{&countingRule{}, &countingRule{}, &countingRule{}},
		executionCounters: new(allExecutionCounters),
	}
	r.prepareSearch()
	pool := newLocalBitmapPool(0)
	pool.fullPostingSize = n
	ranked := []rankedBitmap{
		{childIdx: 0, bits: first, card: first.GetCardinality()},
		{childIdx: 1, bits: even, card: even.GetCardinality()},
		{childIdx: 2, bits: full, card: full.GetCardinality()},
	}
	require.Equal(t, 1, selectNextBitmapOperation(ranked[1:]))
	require.True(t, r.shouldValidateRemaining(first.GetCardinality(), ranked[1:2]))
	dst := roaring.New()
	require.True(t, r.intersectRankedInOrderObserved(0, dst, pool, ranked, nil, nil))
	require.True(t, dst.Equals(roaring.And(first, even)))
	require.Equal(t, uint64(1), r.executionCounters.intersections)
	require.Zero(t, r.executionCounters.containsChecks)
	require.Same(t, full, ranked[2].bits)

	// A temporary posting must remain reachable by the caller for release.
	dst.Clear()
	ranked[2].flags = rankedOwnedFlag
	require.True(t, r.intersectRankedInOrderObserved(0, dst, pool, ranked, nil, nil))
	require.True(t, dst.Equals(roaring.And(first, even)))
	require.Equal(t, uint64(2), r.executionCounters.intersections)
	require.Zero(t, r.executionCounters.containsChecks)
	require.True(t, ranked[1].isOwned())
	require.Same(t, full, ranked[1].bits)
}
