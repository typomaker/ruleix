package ruleix_test

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/typomaker/ruleix"
)

var contentionPlanSink any

// This isolates the read-only plan from mutation and search preparation.
// M1 Max, Go 1.27.3, GOMAXPROCS=4, three interleaved 100x runs:
// 1,048,576 IDs/patch 16 composite scan 9.340ms -> lookup 1.840us;
// 2,184 B and 16 allocs in both. See docs/upsert-contention.md.
func BenchmarkUpsertReadPlan(b *testing.B) {
	for _, mode := range []string{"equality", "composite"} {
		for _, size := range []int{65536, 1048576} {
			for _, batch := range []int{1, 16} {
				b.Run(fmt.Sprintf("%s/%d/%d", mode, size, batch), func(b *testing.B) {
					benchmarkReadPlan(b, mode, size, batch)
				})
			}
		}
	}
}

func benchmarkReadPlan(b *testing.B, mode string, size, batch int) {
	values, ids := make([]syncBenchmarkValue, size+1), make([]int, size+1)
	for i := range values {
		values[i] = syncBenchmarkValue{key: i % 64, lower: i % 128, upper: 256 + i%128}
		ids[i] = i
	}
	values[size] = syncBenchmarkValue{key: -1, lower: 0, upper: 1000}
	ix, err := buildSyncBenchmarkIndex(ruleix.New[syncBenchmarkValue, int](syncBenchmarkSchema(mode)), values, ids)
	if err != nil {
		b.Fatal(err)
	}
	patch := make([][]syncBenchmarkValue, batch)
	for i := range patch {
		patch[i] = []syncBenchmarkValue{{key: 64, lower: 64 + i, upper: 320 + i}}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		pending, _, plan, err := ix.TestOnlyReadPlan(ids[:batch], patch)
		if err != nil {
			b.Fatal(err)
		}
		contentionPlanSink = plan
		runtime.KeepAlive(pending)
	}
}
