package ruleix

import (
	"cmp"
	"fmt"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

type nativeCaptureValue[P any] struct {
	key     int
	op      Operator
	present bool
	payload P
}

func nativeCaptureGet[P any](v nativeCaptureValue[P]) (int, bool) { return v.key, v.present }

func nativeCaptureSchema[P any](
	kind string, get Getter[nativeCaptureValue[P], int],
) Rule[nativeCaptureValue[P]] {
	switch kind {
	case "Ordered":
		return GreaterOrEqual(get, cmp.Compare[int])
	case "AllCompare":
		return All(CompareBy(get, func(v nativeCaptureValue[P]) (Operator, bool) { return v.op, true },
			cmp.Compare[int]), LessOrEqual(get, cmp.Compare[int]))
	case "All":
		return All(GreaterOrEqual(get, cmp.Compare[int]), LessOrEqual(get, cmp.Compare[int]))
	default:
		return CompareBy(
			get, func(v nativeCaptureValue[P]) (Operator, bool) { return v.op, true }, cmp.Compare[int],
		)
	}
}

func nativeCaptureData[P any](kind, mode string) ([]nativeCaptureValue[P], []int) {
	count := 1024
	if kind == "Mixed" {
		count = 2048
	}
	rows, ids := make([]nativeCaptureValue[P], count), make([]int, count)
	operators := []Operator{OperatorEQ, OperatorLT, OperatorLTE, OperatorGT, OperatorGTE}
	for i := range rows {
		rows[i] = nativeCaptureValue[P]{key: i, op: OperatorGTE, present: true}
		ids[i] = i*17 + 2
		if kind == "Mixed" {
			rows[i].op = operators[i%len(operators)]
			if rows[i].op == OperatorEQ {
				ids[i] = 2
			}
		}
		if kind == "Bitmap" {
			ids[i] = 2 + i%32
		}
	}
	if mode == "wildcard" {
		for i := range 4 {
			rows = append(rows, nativeCaptureValue[P]{})
			ids = append(ids, 200000+i)
		}
	}
	return rows, ids
}

func nativeCaptureQueries[P any](mode string, width int) []nativeCaptureValue[P] {
	queries := make([]nativeCaptureValue[P], width)
	for i := range queries {
		queries[i] = nativeCaptureValue[P]{key: 3 + i%5, present: true}
		switch mode {
		case "empty":
			queries[i].present = false
		case "zero":
			queries[i].key = -1
		case "broad":
			queries[i].key = 500
		case "unique":
			queries[i].key = 50 + (i*17)%900
		case "wildcard":
			queries[i].key = i % 4
		}
	}
	return queries
}

func nativeCaptureMatch[P any](kind string, query, row nativeCaptureValue[P]) bool {
	if !row.present {
		return true
	}
	if !query.present {
		return false
	}
	if kind == "Ordered" {
		return query.key >= row.key
	}
	if kind == "All" || kind == "AllCompare" {
		return query.key == row.key
	}
	switch row.op {
	case OperatorEQ:
		return query.key == row.key
	case OperatorLT:
		return query.key < row.key
	case OperatorLTE:
		return query.key <= row.key
	case OperatorGT:
		return query.key > row.key
	case OperatorGTE:
		return query.key >= row.key
	}
	return false
}

func nativeCaptureWant[P any](
	kind string, rows []nativeCaptureValue[P], ids []int, query nativeCaptureValue[P],
) []int {
	accepted := make(map[int]bool)
	for i, row := range rows {
		if nativeCaptureMatch(kind, query, row) {
			accepted[ids[i]] = true
		}
	}
	seen := make(map[int]bool)
	want := []int{-7}
	for _, id := range ids {
		if !seen[id] && accepted[id] {
			want = append(want, id)
		}
		seen[id] = true
	}
	return want
}

func nativeCaptureCheck[P any](t testing.TB, kind, mode string, width int) (
	*Index[nativeCaptureValue[P], int], []nativeCaptureValue[P],
) {
	t.Helper()
	rows, ids := nativeCaptureData[P](kind, mode)
	schema := nativeCaptureSchema(kind, nativeCaptureGet[P])
	index, err := New[nativeCaptureValue[P], int](schema).Build(Zip(rows, ids))
	require.NoError(t, err)
	if kind == "Ordered" || kind == "Compare" {
		require.True(t, index.native, "fixture must execute native kernels")
	}
	queries := nativeCaptureQueries[P](mode, width)
	found := make([][]int, width)
	anyMatch := false
	for i := range found {
		found[i] = []int{-7}
	}
	changed := index.Search(queries, found)
	for i, query := range queries {
		want := nativeCaptureWant(kind, rows, ids, query)
		anyMatch = anyMatch || len(want) > 1
		require.Equal(t, want, found[i], "kind=%s mode=%s row=%d", kind, mode, i)
	}
	require.Equal(t, anyMatch, changed)
	return index, queries
}

func TestNativeCaptureScalar(t *testing.T) {
	for _, kind := range []string{"Ordered", "Compare", "Mixed", "Bitmap", "All", "AllCompare"} {
		for _, mode := range []string{"empty", "zero", "small", "broad", "unique", "wildcard"} {
			t.Run(kind+"/"+mode, func(t *testing.T) {
				for _, width := range []int{1, 2, 5, 15, 16, 100} {
					nativeCaptureCheck[[0]uint64](t, kind, mode, width)
				}
			})
		}
	}
}

// Public Search only, one context/request, no timed getters/counters or bridge.
// A separate GC and two warm calls after fixture/output setup keep setup garbage
// outside the synthetic measurement. Exact source, counts and paired results:
// Dec 6 2026, Go 1.27.3 arm64, P=1/GOGC=100, parent 19ba54f, six paired
// samples: small/100 Ordered 17981.5->12055 ns, Compare 19386.5->12540 ns
// (5000 calls/sample); empty/100 ~80% faster, zero/100 ~72% faster.
// Single small-C requests are neutral; broad/unique batches show no speedup.
// Both small/100 variants allocate zero. See docs/dispatch-candidates.md.
func BenchmarkNativeCapture(b *testing.B) {
	b.Run("Small", func(b *testing.B) { benchmarkNativeCapture[[0]uint64](b) })
	b.Run("Large", func(b *testing.B) { benchmarkNativeCapture[[32]uint64](b) })
}

//nolint:gocognit // Keep the paired fixture matrix outside its unchanged timed Search loop.
func benchmarkNativeCapture[P any](b *testing.B) {
	for _, kind := range []string{"Ordered", "Compare", "Mixed", "Bitmap", "All", "AllCompare"} {
		for _, mode := range []string{"empty", "zero", "small", "broad", "unique", "wildcard"} {
			for _, width := range []int{1, 16, 100} {
				b.Run(fmt.Sprintf("%s/%s/%d", kind, mode, width), func(b *testing.B) {
					b.StopTimer()
					index, queries := nativeCaptureCheck[P](b, kind, mode, width)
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
					if index.native {
						b.ReportMetric(1, "native-index")
					} else {
						b.ReportMetric(0, "native-index")
					}
					b.ReportMetric(float64(width), "conditions/request")
				})
			}
		}
	}
}
