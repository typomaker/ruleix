package ruleix_test

import (
	"fmt"
	"runtime"
	"testing"
	"time"

	"github.com/typomaker/ruleix"
)

func buildEqualityReaderFixture(b *testing.B, size int) *ruleix.Index[syncBenchmarkValue, int] {
	b.Helper()
	ix, err := ruleix.New[syncBenchmarkValue, int](ruleix.Include(func(value syncBenchmarkValue) (int, bool) {
		return value.key, true
	})).Build()
	if err != nil {
		b.Fatal(err)
	}
	ids, values := make([]int, size), make([]syncBenchmarkValue, size)
	rows := make([][]syncBenchmarkValue, size)
	for n := range size {
		ids[n] = n
		values[n].key = n
		rows[n] = values[n : n+1]
	}
	values[size-1].key = -1 // A stable one-result query, independent of the replaced ID.
	if err = ix.Upsert(ids, rows); err != nil {
		b.Fatal(err)
	}
	return ix
}

// Public Search during structural replacement of one unique key at 2Hz.
// Readers use the existing bounded latency histograms and validate every result.
// M1 Max/Go1.27.3/GOMAXPROCS=4, 3 paired 20x runs, 1b836f3 vs 3ce0ad1:
// 1M: median run max42.940/2.793ms, throughput10.397/11.224M searches/s.
// 5M: median run max247.595/3.590ms, throughput6.088/11.564M searches/s.
// Both sustain2Hz. Adverse 1M p99/idle throughput gates remain open;
// see docs/equality-replacement-search.md for complete samples and limits.
func BenchmarkEqualityReplacementReaders(b *testing.B) {
	for _, size := range []int{1000000, 5000000} {
		b.Run(fmt.Sprint(size), func(b *testing.B) {
			ix := buildEqualityReaderFixture(b, size)
			runtime.GC()
			idle := startContentionReaders(ix, size-1)
			time.Sleep(500 * time.Millisecond)
			idleStats, idleSeconds := idle.finish(b)
			ids, values := []int{0}, [][]syncBenchmarkValue{{{key: size}}}
			busy := startContentionReaders(ix, size-1)
			b.ResetTimer()
			started := time.Now()
			deadline := started
			for n := range b.N {
				values[0][0].key = size + n%2
				if err := ix.Upsert(ids, values); err != nil {
					b.Fatal(err)
				}
				deadline = deadline.Add(500 * time.Millisecond)
				if delay := time.Until(deadline); delay > 0 {
					time.Sleep(delay)
				}
			}
			elapsed := time.Since(started).Seconds()
			b.StopTimer()
			busyStats, busySeconds := busy.finish(b)
			reportContentionReaders(b, "idle-search", idleStats, idleSeconds)
			reportContentionReaders(b, "busy-search", busyStats, busySeconds)
			b.ReportMetric(float64(b.N)/elapsed, "updates/s")
		})
	}
}
