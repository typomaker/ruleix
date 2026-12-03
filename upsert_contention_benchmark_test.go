package ruleix_test

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/typomaker/ruleix"
)

// Run with GOMAXPROCS=4, -benchtime=20x and interleaved revision binaries.
// Readers use public Search; reported latency includes scheduling and execution,
// not only mutex wait. M1 Max, Go 1.27.3, three runs, 1,048,576 IDs/patch 16:
// composite reader Upsert p50 15.466 -> 10.748ms with pass-local fingerprints;
// Search observed max 16.770 -> 11.376ms. See docs/upsert-contention.md.
func BenchmarkUpsertSearchContention(b *testing.B) {
	for _, mode := range []string{"equality", "composite"} {
		for _, size := range []int{65536, 262144, 1048576} {
			for _, batch := range []int{1, 16} {
				for _, load := range []string{"isolated", "readers"} {
					b.Run(fmt.Sprintf("%s/%d/%d/%s", mode, size, batch, load), func(b *testing.B) {
						benchmarkUpsertContention(b, mode, size, batch, load == "readers")
					})
				}
			}
		}
	}
}

type contentionReaders struct {
	stop    chan struct{}
	wg      sync.WaitGroup
	stats   []contentionHistogram
	invalid atomic.Bool
	started time.Time
}

func startContentionReaders(ix *ruleix.Index[syncBenchmarkValue, int], expected int) *contentionReaders {
	r := &contentionReaders{stop: make(chan struct{}), stats: make([]contentionHistogram, 3)}
	ready := make(chan struct{}, 3)
	start := make(chan struct{})
	for worker := range r.stats {
		r.wg.Add(1)
		go func(worker int) {
			defer r.wg.Done()
			queries := []syncBenchmarkValue{{key: -1, lower: 100, upper: 200}}
			found := [][]int{make([]int, 0, 1)}
			ready <- struct{}{}
			<-start
			for {
				select {
				case <-r.stop:
					return
				default:
				}
				found[0] = found[0][:0]
				before := time.Now()
				ix.Search(queries, found)
				elapsed := time.Since(before)
				r.stats[worker].add(elapsed)
				if len(found[0]) != 1 || found[0][0] != expected {
					r.invalid.Store(true)
				}
			}
		}(worker)
	}
	for range r.stats {
		<-ready
	}
	r.started = time.Now()
	close(start)
	return r
}

func (r *contentionReaders) finish(b *testing.B) (contentionHistogram, float64) {
	close(r.stop)
	r.wg.Wait()
	elapsed := time.Since(r.started).Seconds()
	if r.invalid.Load() {
		b.Fatal("Search returned a stale or invalid probe result")
	}
	var combined contentionHistogram
	for i := range r.stats {
		combined.merge(&r.stats[i])
	}
	return combined, elapsed
}

func reportContentionReaders(b *testing.B, prefix string, combined contentionHistogram, elapsed float64) {
	b.ReportMetric(float64(combined.count)/elapsed, prefix+"-calls/s")
	b.ReportMetric(combined.percentile(.50)/1000, prefix+"-p50-us")
	b.ReportMetric(combined.percentile(.99)/1000, prefix+"-p99-us")
	b.ReportMetric(combined.percentile(.999)/1000, prefix+"-p999-us")
	b.ReportMetric(float64(combined.maximum)/1000, prefix+"-max-us")
	b.ReportMetric(float64(combined.slow), prefix+"-over20us")
}

func benchmarkUpsertContention(b *testing.B, mode string, size, batch int, readers bool) {
	b.Helper()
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
		patch[i] = make([]syncBenchmarkValue, 1)
	}
	// The unique probe remains untouched by writers. Readers must see it once.
	probe := [][]int{nil}
	ix.Search([]syncBenchmarkValue{{key: -1, lower: 100, upper: 200}}, probe)
	if len(probe[0]) != 1 || probe[0][0] != size {
		b.Fatal("invalid initial probe")
	}
	baseline := startContentionReaders(ix, size)
	time.Sleep(100 * time.Millisecond)
	idleStats, idleSeconds := baseline.finish(b)
	stopProfile := startContentionProfile(b)
	var active *contentionReaders
	if readers {
		active = startContentionReaders(ix, size)
	}
	var updates contentionHistogram
	b.ResetTimer()
	started := time.Now()
	for n := range b.N {
		if readers {
			// Fixed 40 updates/s demand; late updates run immediately, never silently drop.
			if delay := time.Until(started.Add(time.Duration(n) * 25 * time.Millisecond)); delay > 0 {
				time.Sleep(delay)
			}
		}
		for i := range patch {
			patch[i][0] = syncBenchmarkValue{key: 64 + n%2, lower: 64 + i + n%2, upper: 320 + i + n%2}
		}
		before := time.Now()
		err = ix.Upsert(ids[:batch], patch)
		updates.add(time.Since(before))
		if err != nil {
			b.Fatal(err)
		}
	}
	elapsed := time.Since(started).Seconds()
	b.StopTimer()
	if active != nil {
		busyStats, busySeconds := active.finish(b)
		reportContentionReaders(b, "busy-search", busyStats, busySeconds)
	}
	stopProfile()
	reportContentionReaders(b, "idle-search", idleStats, idleSeconds)
	b.ReportMetric(updates.percentile(.50)/1000, "upsert-p50-us")
	b.ReportMetric(updates.percentile(.99)/1000, "upsert-p99-us")
	b.ReportMetric(float64(updates.maximum)/1000, "upsert-max-us")
	b.ReportMetric(float64(b.N)/elapsed, "updates/s")
	// Check real replacements, not only an unchanged-value fast path.
	expectedKey := 64 + (b.N-1)%2
	check := [][]int{nil}
	ix.Search([]syncBenchmarkValue{{key: expectedKey, lower: 128, upper: 256}}, check)
	if len(check[0]) != batch {
		b.Fatalf("updated query returned %d IDs, want %d", len(check[0]), batch)
	}
	for i, id := range check[0] {
		if id != i {
			b.Fatal("updated IDs lost insertion order")
		}
	}
	runtime.KeepAlive(ix)
}
