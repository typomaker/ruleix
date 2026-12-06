package ruleix

import (
	"cmp"
	"fmt"
	"reflect"
	"slices"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOrderedAllCaptureGetterWork(t *testing.T) {
	testOrderedCaptureGetterWork[[0]uint64](t)
	testOrderedCaptureGetterWork[[32]uint64](t)
}

func testOrderedCaptureGetterWork[P any](t *testing.T) {
	t.Helper()
	for _, kind := range []string{"native", "bitmap", "late"} {
		for _, candidates := range []int{1, 2, 8, 16} {
			rows, ids := orderedCaptureRows[P](kind, "hit", candidates)
			reads := 0
			get := func(v orderedCaptureRow[P]) (int, bool) { reads++; return v.value, v.present }
			index, err := New[orderedCaptureRow[P], int](orderedCaptureSchema(kind, get)).Build(Zip(rows, ids))
			require.NoError(t, err)
			for _, width := range []int{1, 16, 100} {
				for _, mode := range []string{"hit", "reject", "missing", "empty", "distinct"} {
					queries := orderedCaptureQueries[P](mode, candidates, width)
					found := make([][]int, width)
					reads = 0
					index.Search(queries, found)
					// Public paths above eight retain independent planner/cache
					// reads; their work is recorded by the paired work report.
					// The direct 16-ID test below isolates one preparation.
					if candidates <= allCandidateScanLimit {
						want := width
						if kind == "late" || mode == "empty" {
							want = 0
						}
						require.Equal(t, want, reads, "kind=%s candidates=%d width=%d mode=%s", kind, candidates, width, mode)
					}
					for i, query := range queries {
						require.Equal(t, orderedCaptureWant(kind, rows, ids, query), found[i])
					}
				}
			}
		}
	}
}

func TestOrderedCapturedRangeMatchesAllDirections(t *testing.T) {
	type row struct {
		value   int
		present bool
	}
	for _, build := range []func(Getter[row, int], Compare[int]) Rule[row]{
		Less[row, int], LessOrEqual[row, int], Greater[row, int], GreaterOrEqual[row, int],
	} {
		reads := 0
		get := func(v row) (int, bool) { reads++; return v.value, v.present }
		rows := make([]row, 1024)
		ids := make([]int, len(rows))
		for i := range rows {
			rows[i] = row{i, true}
			ids[i] = i
		}
		rows[0].present = false
		index, err := New[row, int](build(get, cmp.Compare[int])).Build(Zip(rows, ids))
		require.NoError(t, err)
		rule := unwrapExecutionRule(index.root).(*orderedRule[row, int])
		var candidates [2 * allCandidateScanLimit]uint32
		copy(candidates[:], []uint32{0, 1, 7, 31, 32, 63, 64, 65, 127, 128, 511, 512, 513, 1000, 1022, 1023})
		for _, query := range []row{{0, true}, {63, true}, {64, true}, {512, true}, {1024, true}, {-1, true}, {}} {
			var expected uint64
			for slot, id := range candidates[:] {
				if rule.matchesID(query, id) {
					expected |= uint64(1) << slot
				}
			}
			reads = 0
			require.Equal(t, expected, rule.filterOrderedCandidates(query, candidates, 65535))
			require.Equal(t, 1, reads)
		}
		reads = 0
		require.Equal(t, uint64(1), rule.filterOrderedCandidates(row{1, true}, candidates, 1))
		require.Zero(t, reads)
		require.Zero(t, rule.filterOrderedCandidates(row{1, true}, candidates, 0))
	}
}

func TestOrderedCaptureAliasesMatchMaterialization(t *testing.T) {
	rows, ids := orderedCaptureRows[[0]uint64]("native", "wildcard", 8)
	for i := range ids {
		ids[i] = i % 128
	}
	schema := orderedCaptureSchema("native", orderedCaptureGet[[0]uint64])
	index, err := New[orderedCaptureRow[[0]uint64], int](schema).Build(Zip(rows, ids))
	require.NoError(t, err)
	for _, mode := range []string{"hit", "reject", "partial", "missing", "empty"} {
		query := orderedCaptureQueries[[0]uint64](mode, 8, 1)[0]
		found := [][]int{{-7}}
		index.Search([]orderedCaptureRow[[0]uint64]{query}, found)
		require.Equal(t, append([]int{-7}, materializeAllOracle(index, query)...), found[0])
	}
}

func TestOrderedCaptureFlagFitsExistingAllPadding(t *testing.T) {
	typ := reflect.TypeFor[allRule[int]]()
	var fields []reflect.StructField
	for i := range typ.NumField() {
		f := typ.Field(i)
		if f.Name != "orderedCandidates" {
			fields = append(fields, reflect.StructField{Name: fmt.Sprintf("Field%d", i), Type: f.Type})
		}
	}
	require.Equal(t, reflect.StructOf(fields).Size(), typ.Size())
}

func TestOrderedCaptureConcurrentCalls(t *testing.T) {
	index, _ := orderedCaptureFixture[[0]uint64](t, "native", "hit", 8, 16)
	rows, ids := orderedCaptureRows[[0]uint64]("native", "hit", 8)
	failures := make(chan error, 8)
	var wg sync.WaitGroup
	for worker := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for turn := range 24 {
				mode := []string{"hit", "reject", "missing", "distinct"}[(worker+turn)%4]
				queries := orderedCaptureQueries[[0]uint64](mode, 8, 16)
				found := make([][]int, len(queries))
				index.Search(queries, found)
				for i, query := range queries {
					if !slices.Equal(orderedCaptureWant("native", rows, ids, query), found[i]) {
						failures <- fmt.Errorf("worker %d turn %d row %d differs", worker, turn, i)
						return
					}
				}
			}
		}()
	}
	wg.Wait()
	close(failures)
	for err := range failures {
		require.NoError(t, err)
	}
}
