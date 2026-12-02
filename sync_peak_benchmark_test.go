package ruleix_test

import (
	"cmp"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"github.com/typomaker/ruleix"
)

// Apple M1 Max, Go 1.27.3, three interleaved runs: ordinary extra peak
// 4438352 -> 167264 B; unique compact bounds 54008648 -> 2686864 B.
// See docs/incremental-sync-evidence.md. Use GOMAXPROCS=1 and
// -benchtime=1x: heap sampling measures a 16-ID patch in a 65,536-ID index.
// Sampling overhead is intentional; ns/op is not a latency result for this probe.
func BenchmarkSyncRefreshPeak(b *testing.B) { benchmarkSyncPeak(b, false) }

func BenchmarkSyncCompactRefreshPeak(b *testing.B) { benchmarkSyncPeak(b, true) }

func benchmarkSyncPeak(b *testing.B, unique bool) {
	b.Helper()
	values, ids := make([]syncBenchmarkValue, 65536), make([]int, 65536)
	for i := range values {
		values[i] = syncBenchmarkValue{i % 64, i % 128, 256 + i%128}
		if unique {
			values[i].lower, values[i].upper = i, 100000+i
		}
		ids[i] = i
	}
	schema := syncBenchmarkSchema("composite")
	if unique {
		schema = ruleix.All(ruleix.Include(syncBenchmarkKey),
			ruleix.Between(syncBenchmarkLower, syncBenchmarkUpper, cmp.Compare[int]))
	}
	builder := ruleix.New[syncBenchmarkValue, int](schema)
	ix, err := buildSyncBenchmarkIndex(builder, values, ids)
	if err != nil {
		b.Fatal(err)
	}
	for n := range b.N {
		previous := ix
		for i := 0; i < 16; i++ {
			values[i].key = 128 + n%2
			if unique {
				values[i].lower, values[i].upper = 50000+i+n%2, 150000+i+n%2
			}
		}
		runtime.GC()
		runtime.GC()
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		var peak atomic.Uint64
		peak.Store(before.HeapAlloc)
		done, joined := make(chan struct{}), make(chan struct{})
		go sampleSyncPeak(&peak, done, joined)
		ix, err = refreshSyncBenchmarkIndex(builder, ix, values, ids)
		if err != nil {
			close(done)
			<-joined
			b.Fatal(err)
		}
		runtime.ReadMemStats(&after)
		close(done)
		<-joined
		maximum := max(peak.Load(), after.HeapAlloc)
		b.ReportMetric(float64(maximum-before.HeapAlloc), "peak-extra-B/refresh")
		found := make([][]int, 1)
		query := syncBenchmarkValue{key: values[0].key, lower: 130, upper: 250}
		if unique {
			query.lower, query.upper = values[15].lower, values[0].upper
		}
		ix.Search([]syncBenchmarkValue{query}, found)
		if len(found[0]) != 16 {
			b.Fatalf("patch returned %d IDs, want 16", len(found[0]))
		}
		runtime.KeepAlive(previous)
		runtime.KeepAlive(ix)
		runtime.KeepAlive(values)
		runtime.KeepAlive(ids)
	}
}

func sampleSyncPeak(peak *atomic.Uint64, done, joined chan struct{}) {
	defer close(joined)
	ticker := time.NewTicker(250 * time.Microsecond)
	defer ticker.Stop()
	for {
		select {
		case <-done:
			return
		case <-ticker.C:
			var sample runtime.MemStats
			runtime.ReadMemStats(&sample)
			for old := peak.Load(); sample.HeapAlloc > old; old = peak.Load() {
				if peak.CompareAndSwap(old, sample.HeapAlloc) {
					break
				}
			}
		}
	}
}
