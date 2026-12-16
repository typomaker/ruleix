package ruleix

import (
	"math"
	"slices"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPreparedGroups(t *testing.T) {
	for _, shape := range []string{"B", "G", "BG", "EBG", "GBEG"} {
		for _, layout := range []string{"mixed", "cluster"} {
			ix := trialIndex(t, wideSchema(shape), preparedEntries(2048, layout), 0)
			root := ix.root.(*allRule[wideRow])
			q := append(preparedBank(2048)[0], preparedBank(2048)[1]...)
			for i := range q {
				switch i % 10 {
				case 0:
					q[i].point.Lat = math.NaN()
				case 1:
					q[i].noPoint = true
				case 2:
					q[i].noTag = true
				case 3:
					q[i].noFrom = true
				case 4:
					q[i].noUntil = true
				case 5:
					q[i].point.Lat -= 2
				case 6:
					q[i].point.Lat = 86
				case 7:
					q[i].tag = 123
				}
			}
			want := preparedDest(len(q))
			yes := ix.searchBatch(q, want, batchLocal, nil)
			for _, mode := range groupTrials {
				ix.prepared = root.prepareGroups(mode.f)
				dst := preparedDest(len(q))
				require.Equal(t, yes, ix.Search(q, dst))
				for i := range dst {
					require.True(t, slices.Equal(want[i], dst[i]), "%s %s %s row %d", shape, layout, mode.name, i)
				}
			}
		}
	}
}

func preparedDest(n int) [][]int {
	dst := make([][]int, n)
	for i := range dst {
		dst[i] = []int{-1}
	}
	return dst
}

func TestPreparedBoundaries(t *testing.T) {
	var rows []wideRow
	var ids []int
	for group, k := range []int{1, 32, 33, 63, 64, 65, 127, 128, 129, 2048, 2049} {
		for i := range k {
			row := wideRow{gate: group, point: GeoPoint{Lon: 180}, from: i % 5}
			if i%7 == 0 {
				row.point.Lat = 90
			}
			rows = append(rows, row)
			ids = append(ids, len(ids))
		}
	}
	ix := trialIndex(t, preparedSchema("G", "radii"), Zip(rows, ids), 127)
	require.Len(t, ix.prepared.groups, 8)
	require.Nil(t, ix.prepared.lookup(1, nil))
	q := make([]wideRow, 200)
	for i := range q {
		q[i].gate = i % 11
		q[i].point = []GeoPoint{{Lon: -180}, {Lat: 90}, {Lat: 89}, {Lon: 180 - 500/earthRadiusMeters*180/math.Pi}, {}}[i%5]
	}
	want := preparedDest(len(q))
	yes := ix.searchBatch(q, want, batchLocal, nil)
	for _, f := range []groupFeatures{decodeGroup, 127, maskGroup, boundGroup, boundBlocks} {
		ix.prepared = ix.root.(*allRule[wideRow]).prepareGroups(f)
		dst := preparedDest(len(q))
		require.Equal(t, yes, ix.Search(q, dst))
		require.Equal(t, want, dst)
	}
}

func TestPreparedAdaptive(t *testing.T) {
	for _, layout := range []string{"mixed", "blocks", "scatter", "cluster"} {
		shape := "G"
		if layout == "mixed" {
			shape = "EBG"
		}
		ix, err := New[wideRow, int](wideSchema(shape)).Build(preparedEntries(16384, layout))
		require.NoError(t, err)
		require.NotNil(t, ix.prepared)
		for _, g := range ix.prepared.groups {
			switch layout {
			case "mixed":
				require.NotNil(t, g.columns[0].wild)
			case "blocks":
				require.NotEmpty(t, g.columns[0].blocks)
			case "cluster", "scatter":
				require.NotEmpty(t, g.ids)
			}
		}
		q := preparedBank(16384)[0]
		want := preparedDest(len(q))
		yes := ix.searchBatch(q, want, batchLocal, nil)
		var wg sync.WaitGroup
		for range 4 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				dst := preparedDest(len(q))
				if ix.Search(q, dst) != yes || !slices.EqualFunc(dst, want, slices.Equal[[]int]) {
					t.Error("concurrent prepared search mismatch")
				}
			}()
		}
		wg.Wait()
	}
}

func TestPreparedAdmission(t *testing.T) {
	for _, shape := range []string{"E", "B"} {
		ix := trialIndex(t, wideSchema(shape), preparedEntries(16384, "cluster"), adaptiveGroup)
		require.Nil(t, ix.prepared)
	}
	ix := trialIndex(t, wideSchema("G"), preparedEntries(256, "cluster"), adaptiveGroup)
	require.Nil(t, ix.prepared)
	root := ix.root.(*allRule[wideRow])
	root.emptyKeys = 0
	require.Nil(t, root.prepareGroups(127))
	var box groupBox
	box.reset()
	circle := newGeoCircle(GeoPoint{}, math.Pi*earthRadiusMeters, 0)
	box.expand(&circle)
	require.True(t, box.contains(geoVector{-1, 0, 0}))
}

// Control spare capacity explicitly so both sides of the prefix decision
// remain covered across runtime slice growth policies.
func TestPreparedPrefix(t *testing.T) {
	ix := trialIndex(t, wideSchema("G"), preparedEntries(16384, "scatter"), 0)
	root := ix.root.(*allRule[wideRow])
	tree := root.children[1].(groupProjector).groupData().tree
	r := tree.cover.(*referenceBVH)
	r.nodes = trimGroupData(r.nodes)
	tree.box = &r.nodes[0].geoNode
	grow := func(extra int) {
		circles := make([]geoCircle, len(tree.circles), len(tree.circles)+extra)
		copy(circles, tree.circles)
		tree.circles = circles
	}
	grow(700)
	require.Nil(t, root.prepareGroups(adaptiveGroup))
	grow(1400)
	ix.prepared = root.prepareGroups(adaptiveGroup)
	require.NotNil(t, ix.prepared)
	require.GreaterOrEqual(t, len(ix.prepared.groups), 32)
	require.Less(t, len(ix.prepared.groups), 64)
	require.Equal(t, len(tree.circles), cap(tree.circles))
	q := preparedBank(16384)[0]
	for i := range q {
		q[i].gate = i % 64
	}
	want, dst := preparedDest(len(q)), preparedDest(len(q))
	require.Equal(t, ix.searchBatch(q, want, batchLocal, nil), ix.Search(q, dst))
	require.Equal(t, want, dst)
}

func TestPreparedBudget(t *testing.T) {
	ix := trialIndex(t, wideSchema("BG"), preparedEntries(4096, "cluster"), 0)
	root := ix.root.(*allRule[wideRow])
	tree := root.children[2].(groupProjector).groupData().tree
	circles := make([]geoCircle, len(tree.circles), len(tree.circles)+4096)
	copy(circles, tree.circles)
	tree.circles = circles
	plan := root.prepareGroups(adaptiveGroup)
	require.NotNil(t, plan)
	for _, g := range plan.groups {
		require.Len(t, g.columns[0].pairs, 256)
		require.Len(t, g.columns[1].heads, 256)
		require.NotNil(t, g.columns[1].box)
		require.Nil(t, g.columns[1].blocks)
	}
}
