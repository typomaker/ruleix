package ruleix

import (
	"cmp"
	"fmt"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

type orderedCaptureRow[P any] struct {
	group, gate, value int
	present            bool
	payload            P
}

func orderedCaptureGet[P any](v orderedCaptureRow[P]) (int, bool) { return v.value, v.present }

func orderedCaptureSchema[P any](kind string, get Getter[orderedCaptureRow[P], int]) Rule[orderedCaptureRow[P]] {
	group := Include(func(v orderedCaptureRow[P]) (int, bool) { return v.group, true })
	ordered := GreaterOrEqual(get, cmp.Compare[int])
	if kind == "late" {
		gate := Include(func(v orderedCaptureRow[P]) (int, bool) { return v.gate, true })
		return All(group, gate, ordered)
	}
	return All(group, ordered)
}

func orderedCaptureRows[P any](kind, mode string, candidates int) ([]orderedCaptureRow[P], []int) {
	rows := make([]orderedCaptureRow[P], 1024)
	ids := make([]int, len(rows))
	for i := range rows {
		rows[i] = orderedCaptureRow[P]{group: 2, gate: 2, value: i, present: true}
		if kind == "bitmap" {
			rows[i].value = i / 32
		}
		if kind == "bitmap" && (mode == "anchor2" || mode == "anchor8") {
			rows[i].value = i
			if i >= 8 {
				rows[i].value = 8 + (i-8)/32
			}
		}
		if i < candidates {
			rows[i].group = 1
		}
		if i >= 512 {
			rows[i].gate = 1
		}
		if mode == "wildcard" && i < candidates/2 {
			rows[i].present = false
		}
		ids[i] = 100 + i*7
	}
	return rows, ids
}

func orderedCaptureQueries[P any](mode string, candidates, width int) []orderedCaptureRow[P] {
	queries := make([]orderedCaptureRow[P], width)
	for i := range queries {
		query := orderedCaptureRow[P]{group: 1, gate: 1, value: 2000, present: true}
		switch mode {
		case "distinct":
			query.value += i
		case "reject":
			query.value = -1
		case "partial":
			query.value = candidates / 2
		case "anchor2":
			query.value = 1
		case "anchor8":
			query.value = 7
		case "missing":
			query.present = false
		case "empty":
			query.group = 99
		}
		queries[i] = query
	}
	return queries
}

func orderedCaptureWant[P any](kind string, rows []orderedCaptureRow[P], ids []int, query orderedCaptureRow[P]) []int {
	var found []int
	for i, row := range rows {
		if row.group == query.group && (kind != "late" || row.gate == query.gate) &&
			(!row.present || query.present && row.value <= query.value) {
			found = append(found, ids[i])
		}
	}
	return found
}

func orderedCaptureFixture[P any](
	t testing.TB, kind, mode string, candidates, width int,
) (*Index[orderedCaptureRow[P], int], []orderedCaptureRow[P]) {
	t.Helper()
	rows, ids := orderedCaptureRows[P](kind, mode, candidates)
	index, err := New[orderedCaptureRow[P], int](orderedCaptureSchema(kind, orderedCaptureGet[P])).Build(Zip(rows, ids))
	require.NoError(t, err)
	require.Equal(t, kind != "bitmap", index.native)
	queries := orderedCaptureQueries[P](mode, candidates, width)
	found := make([][]int, width)
	for i := range found {
		found[i] = []int{-7}
	}
	changed := index.Search(queries, found)
	anyFound := false
	for i, query := range queries {
		want := orderedCaptureWant(kind, rows, ids, query)
		require.Equal(t, append([]int{-7}, want...), found[i])
		anyFound = anyFound || len(want) != 0
	}
	require.Equal(t, anyFound, changed)
	return index, queries
}

// This common scalar body runs against both parent and candidate binaries.
func TestOrderedAllCaptureScalar(t *testing.T) {
	for _, kind := range []string{"native", "bitmap", "late"} {
		for _, mode := range []string{
			"hit", "reject", "partial", "missing", "empty", "wildcard", "distinct", "anchor2", "anchor8",
		} {
			for _, candidates := range []int{1, 2, 8, 16} {
				for _, width := range []int{1, 16, 100} {
					orderedCaptureFixture[[0]uint64](t, kind, mode, candidates, width)
				}
			}
		}
	}
	orderedCaptureFixture[[32]uint64](t, "native", "distinct", 8, 100)
}

// Public Search only. Setup/scalar checks, GC and two warm calls are untimed.
// Dec 6 2026, Go 1.27.3 arm64, P=1/GOGC=100, parent 104e74c, six paired
// samples: native small-C 8 IDs/100 queries 74614->45434 ns (-39.11%);
// native 2 IDs/1 query 344.2->268.5 ns (-21.99%). Calls/sample: 1000 and
// 20000 respectively. Full input definitions and controls:
// docs/all-ordered-capture.md. Production speedup is not established.
func BenchmarkOrderedAllCapture(b *testing.B) {
	b.Run("Small", func(b *testing.B) { benchmarkOrderedCapture[[0]uint64](b) })
	b.Run("Large", func(b *testing.B) { benchmarkOrderedCapture[[32]uint64](b) })
}

func benchmarkOrderedCapture[P any](b *testing.B) {
	for _, kind := range []string{"native", "bitmap", "late"} {
		for _, mode := range []string{
			"hit", "reject", "partial", "missing", "empty", "wildcard", "distinct", "anchor2", "anchor8",
		} {
			for _, candidates := range []int{1, 2, 8, 16, 512} {
				for _, width := range []int{1, 16, 100} {
					name := fmt.Sprintf("%s/%s/%d/%d", kind, mode, candidates, width)
					b.Run(name, func(b *testing.B) {
						benchmarkOrderedCaptureCase[P](b, kind, mode, candidates, width)
					})
				}
			}
		}
	}
}

func benchmarkOrderedCaptureCase[P any](b *testing.B, kind, mode string, candidates, width int) {
	b.StopTimer()
	index, queries := orderedCaptureFixture[P](b, kind, mode, candidates, width)
	found := make([][]int, width)
	for i := range found {
		found[i] = make([]int, 0, len(index.values))
	}
	reset := func() {
		for i := range found {
			found[i] = found[i][:0]
		}
	}
	runtime.GC()
	for range 2 {
		reset()
		index.Search(queries, found)
	}
	b.ReportAllocs()
	b.ResetTimer()
	b.StartTimer()
	for range b.N {
		reset()
		index.Search(queries, found)
	}
	b.StopTimer()
	b.ReportMetric(float64(width), "conditions/request")
	b.ReportMetric(float64(candidates), "source-IDs/request-row")
}

// Untimed work report is run separately on both compiled public binaries.
// The timed benchmark always uses orderedCaptureGet and cmp.Compare directly.
func TestOrderedCaptureWorkReport(t *testing.T) {
	for _, kind := range []string{"native", "bitmap", "late"} {
		for _, candidates := range []int{1, 2, 8, 16} {
			rows, ids := orderedCaptureRows[[0]uint64](kind, "hit", candidates)
			reads, comparisons := 0, 0
			get := func(v orderedCaptureRow[[0]uint64]) (int, bool) { reads++; return v.value, v.present }
			compare := func(a, b int) int { comparisons++; return cmp.Compare(a, b) }
			group := Include(func(v orderedCaptureRow[[0]uint64]) (int, bool) { return v.group, true })
			ordered := GreaterOrEqual(get, compare)
			schema := All(group, ordered)
			if kind == "late" {
				schema = All(group, Include(func(v orderedCaptureRow[[0]uint64]) (int, bool) { return v.gate, true }), ordered)
			}
			index, err := New[orderedCaptureRow[[0]uint64], int](schema).Build(Zip(rows, ids))
			require.NoError(t, err)
			for _, width := range []int{1, 16, 100} {
				queries := orderedCaptureQueries[[0]uint64]("hit", candidates, width)
				found := make([][]int, width)
				reads, comparisons = 0, 0
				index.Search(queries, found)
				for i, query := range queries {
					require.Equal(t, orderedCaptureWant(kind, rows, ids, query), found[i])
				}
				t.Logf("kind=%s candidates=%d width=%d getters=%d comparisons=%d", kind, candidates, width, reads, comparisons)
			}
		}
	}
}
