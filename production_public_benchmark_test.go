package ruleix_test

import (
	"context"
	"fmt"
	"runtime"
	"runtime/pprof"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/typomaker/ruleix"
)

// House comparison on the 1a05ec28 engine, M1 Max Go 1.27.3, GOMAXPROCS=1 GOGC=100,
// 3 x 10000x Fresh/mixed/100 UUID p50 12.17 us, p95 16.83 us. See docs/production-public-benchmark.md.
// Store-radius comparison on e3424c7f, M1 Max Go 1.27.3, GOMAXPROCS=1 GOGC=100,
// 2 x 10000x, Fresh/mixed/100 UUID 13,940.5 ns, p99 23,791.5 ns, zero allocations.
// BenchmarkProductionBatch measures public Search with unique 100-condition
// Fresh requests and separate Repeated controls. Original dump: 96,630 rows,
// 1,447 distinct IDs. M1 Max, Go 1.27.3, GOMAXPROCS=1, GOGC=100; 1,000,000x,
// six interleaved samples per binary, 8f71207 versus final shared-byte source:
// mean 15,466.5 -> 15,411 ns/request; p99 27,291.5 -> 27,208.5;
// p99.9 37,125 -> 36,708; both 0 B/op and 0 allocations/op.
// Generation, output allocation and fixed sample storage are outside timing.
// Reproduce with public-production/run.py --suite long; recorded test harness
// is pinned at 23019df. See docs/production-public-benchmark.md for exact source
// identities, batch composition, failed corrections, controls and limitations.
// Current route ablation: production 70d89aa, shared da37b20 fixtures, 20000x
// and six interleaved samples/route: ordinary Local 36671 -> Typed 15615.5 ns,
// 771 -> 0 B/op and 9 -> 0 allocations/op. One context/request on both routes;
// only the public strategy constant differs. See docs/batch-route-verification.md.
// Latest Between audit: 16d2cdc versus final source, six paired 10000x runs,
// original dump and pre-timing GC: Fresh mixed/broad +0.4%/-0.6% (unresolved),
// unchanged 0 B/op and 0 allocations/op. See docs/between-optimizations.md.
func BenchmarkProductionBatch(b *testing.B) {
	rows, ids := loadProductionDumpBenchmark(b)
	index, err := ruleix.New[productionDumpConstraint, uuid.UUID](productionDumpSchema()).Build(ruleix.Zip(rows, ids))
	require.NoError(b, err)
	for _, fresh := range []bool{true, false} {
		name := "Repeated"
		if fresh {
			name = "Fresh"
		}
		b.Run(name, func(b *testing.B) {
			modes := []string{"mixed", "tiny", "medium", "broad", "zero", "storezero", "slotzero", "intersectzero"}
			if !fresh {
				modes = append(modes, "rotate", "identical", "unrelated", "partial", "alternating")
			}
			for _, mode := range modes {
				b.Run(mode, func(b *testing.B) {
					bank := productionBatchRequests(b, rows, ids, mode)
					lengths := []int{100}
					if !fresh {
						lengths = []int{0, 1, 5, 15, 100}
					}
					for _, length := range lengths {
						b.Run(fmt.Sprint(length), func(b *testing.B) {
							benchmarkPublicProductionCase(b, index, bank, fresh, length, len(rows))
						})
					}
				})
			}
		})
	}
}

func benchmarkPublicProductionCase(
	b *testing.B, index *ruleix.Index[productionDumpConstraint, uuid.UUID],
	bank [][]productionDumpConstraint, fresh bool, length, rows int,
) {
	benchmarkProductionStream(b, index, bank, fresh, length, rows,
		func(dst, src []productionDumpConstraint) { copy(dst, src) })
}

// Both schemas use exactly the same stream. Translate the native input
// before starting the timer and measure the same public Search call.
func benchmarkProductionStream[T any](
	b *testing.B, index *ruleix.Index[T, uuid.UUID], bank [][]productionDumpConstraint,
	fresh bool, length, rows int, project func([]T, []productionDumpConstraint),
) {
	require.NotEmpty(b, bank)
	for _, request := range bank {
		require.Len(b, request, productionDumpOffersPerRequest)
	}
	stream := newProductionRequestStream(b, bank, fresh)
	generation := pprof.WithLabels(context.Background(), pprof.Labels("phase", "generation"))
	search := pprof.WithLabels(context.Background(), pprof.Labels("phase", "search"))
	defer pprof.SetGoroutineLabels(context.Background())
	// Every Fresh offer belongs to the bank. Its maximum observed output length
	// therefore bounds every generated offer without reserving the entire index.
	found := make([][]uuid.UUID, length)
	reset := func() {
		for i := range found {
			found[i] = found[i][:0]
		}
	}
	outputCapacity, hits, matches := warmProductionBank(index, bank, found, project, reset)
	for i := range found {
		found[i] = make([]uuid.UUID, 0, outputCapacity)
	}
	const chunkSize = 256
	chunk := make([]T, chunkSize*length)
	raw := make([]productionDumpConstraint, length)
	samples := make([]time.Duration, b.N)
	// Normalize the live heap after building, warming and allocating samples.
	// Short controls must not inherit a preceding benchmark's GC trigger point.
	// Search allocations and all GC during measured requests remain timed.
	runtime.GC()
	b.ReportAllocs()
	b.ResetTimer()
	b.StopTimer()
	for start := 0; start < b.N; start += chunkSize {
		count := min(chunkSize, b.N-start)
		pprof.SetGoroutineLabels(generation)
		for j := range count {
			stream.fill(b, raw)
			project(chunk[j*length:(j+1)*length], raw)
		}
		pprof.SetGoroutineLabels(search)
		b.StartTimer()
		for j := range count {
			reset()
			before := time.Now()
			index.Search(chunk[j*length:(j+1)*length], found)
			samples[start+j] = time.Since(before)
		}
		b.StopTimer()
	}
	slices.Sort(samples)
	b.ReportMetric(float64(samples[(50*len(samples)+99)/100-1].Nanoseconds()), "p50-ns/request")
	b.ReportMetric(float64(samples[(95*len(samples)+99)/100-1].Nanoseconds()), "p95-ns/request")
	b.ReportMetric(float64(samples[(99*len(samples)+99)/100-1].Nanoseconds()), "p99-ns/request")
	b.ReportMetric(float64(samples[(999*len(samples)+999)/1000-1].Nanoseconds()), "p99.9-ns/request")
	b.ReportMetric(float64(length), "conditions/request")
	b.ReportMetric(float64(rows), "rows/index")
	b.ReportMetric(float64(outputCapacity), "output-capacity/offer")
	if length > 0 {
		offers := float64(length * len(bank))
		b.ReportMetric(float64(matches)/offers, "bank-matches/offer")
		b.ReportMetric(float64(hits)/offers, "bank-hit-fraction")
	}
	if fresh {
		b.ReportMetric(float64(len(stream.seen)), "unique-requests")
	}
}

func warmProductionBank[T any](
	index *ruleix.Index[T, uuid.UUID], bank [][]productionDumpConstraint, found [][]uuid.UUID,
	project func([]T, []productionDumpConstraint), reset func(),
) (capacity, hits, matches int) {
	length := len(found)
	warm := make([]T, length)

	for pass := range 2 {
		for _, request := range bank {
			reset()
			project(warm, request[:length])
			index.Search(warm, found)
			for _, result := range found {
				if pass == 0 && len(result) > 0 {
					hits++
					matches += len(result)
				}
				capacity = max(capacity, len(result))
			}
		}
	}
	return capacity, hits, matches
}
