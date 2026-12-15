package ruleix

import (
	"math"
	"slices"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBatchOrderChangesWithQuery(t *testing.T) {
	for _, shape := range []string{"EBG", "GBE", "BEG"} {
		ix, q := orderFixture(t, shape, 256, "vary")
		r := ix.root.(*allRule[wideRow])
		require.Zero(t, r.uniformKeys)
		require.True(t, r.useOrder(0, 256, 8))
		cols := r.residuals(0)
		source := r.children[0].(candidateMaskSource[wideRow]).candidateMaskPosting(q[0])
		ids := batchPostingIDs(source, nil)
		// Include a known survivor in the sample for all three probes.
		for _, id := range ids {
			if r.children[cols[0]].(candidateMaskSource[wideRow]).candidateMaskPosting(q[0]).contains(id) {
				ids = append([]uint32{id}, ids...)
				break
			}
		}
		for _, kind := range []byte{'E', 'B', 'G'} {
			v := q[0]
			v.from, v.until = 16, 1
			switch kind {
			case 'E':
				v.tag = -1
			case 'B':
				v.until = 100
			case 'G':
				v.point.Lat = -50
			}
			var sample orderSample
			plan := r.planGroup([]wideRow{v}, []int{0}, ids, -1, cols, &sample)
			first := cols[plan.slots[0]]
			require.Equal(t, kind, shape[first-1], "shape=%s", shape)
		}
	}
}

func TestBatchOrderProof(t *testing.T) {
	ix, q := orderFixture(t, "EBG", 128, "common")
	r := ix.root.(*allRule[wideRow])
	require.Equal(t, uint8(1), r.uniformKeys)
	require.True(t, r.useOrder(0, 128, 1))
	require.False(t, r.useOrder(1, 128, 1))
	require.False(t, r.useOrder(0, 8, 1))
	_, sets := groupAnchor(r)
	tree := &r.children[r.circleChild-1].(*geoRule[wideRow]).tree
	require.False(t, uniformCircles(&geoTree{}, sets))
	id := batchPostingIDs(&sets[0], nil)[0]
	c := &tree.circles[tree.heads[id]-1]
	c.next = 1
	require.False(t, uniformCircles(tree, sets))
	c.next = 0
	for i := range tree.circles {
		tree.circles[i].chord2 = 0
	}
	c.chord2 = math.Copysign(0, -1)
	require.False(t, uniformCircles(tree, sets))
	c.chord2 = 0
	for i := range q {
		switch i % 5 {
		case 0:
			q[i].point.Lat = math.NaN()
		case 1:
			q[i].noPoint = true
		case 2:
			q[i].point.Lat = float64(q[i].gate)
		}
	}
	checkOrderRequests(t, ix, q)
}

func TestBatchOrderConcurrent(t *testing.T) {
	for _, layout := range []string{"vary", "common", "wild"} {
		ix, q := orderFixture(t, "GBE", 256, layout)
		q = append(q, q...)
		want := preparedDest(len(q))
		yes := ix.searchBatch(q, want, batchLocal, nil)
		var wg sync.WaitGroup
		for range 4 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				dst := preparedDest(len(q))
				if ix.Search(q, dst) != yes || !slices.EqualFunc(dst, want, slices.Equal[[]int]) {
					t.Error("concurrent plan changed results")
				}
			}()
		}
		wg.Wait()
	}
}

func TestBatchOrderGuards(t *testing.T) {
	ix, _ := orderFixture(t, "EB", 128, "equal")
	r := ix.root.(*allRule[wideRow])
	require.True(t, r.useOrder(0, 128, 4))
	require.False(t, r.useOrder(0, 127, 4))
	require.False(t, r.useOrder(0, 128, 3))
	r.prepareOrder(geoFirst)
	require.Equal(t, originalOrder, r.order)
	r.prepareOrder(originalOrder)
	require.False(t, r.useOrder(0, 256, 8))
}

func TestBatchOrderMixedPoints(t *testing.T) {
	for _, k := range []int{32, 128} {
		ix, q := orderFixture(t, "GBE", k, "common")
		for i := range q {
			q[i].point.Lat = float64(q[i].gate)
			switch i % 4 {
			case 0:
				q[i].noPoint = true
			case 2:
				q[i].point.Lat += 0.5
			}
		}
		checkOrderRequests(t, ix, q)
		// Exercise the representative lookup and original rows without columns.
		ix.prepared = nil
		checkOrderRequests(t, ix, q)
	}
}
