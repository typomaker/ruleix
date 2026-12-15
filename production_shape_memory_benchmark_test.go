//nolint:lll // Production-shaped getters stay inline for benchmark fidelity.
package ruleix_test

import (
	"runtime"
	"sync"
	"testing"

	"github.com/typomaker/ruleix"
)

// M1 Max, Go 1.27.3, CPU=1, 10x smoke (Repeated/Batch=1)
// 26304 ns/op, 15365 B/op, 24 allocs/op. See docs/production-public-benchmark.md.
func BenchmarkProductionShapeEqualityOnlySearch(b *testing.B) {
	constraints, ids := productionBenchmarkData()
	index, err := ruleix.New[productionBenchmarkConstraint, productionBenchmarkID](
		productionBenchmarkEqualityOnlySchema(),
	).Build(ruleix.Zip(constraints, ids))
	if err != nil {
		b.Fatal(err)
	}
	queries := [...]productionBenchmarkConstraint{
		productionBenchmarkQuery(100),
		productionBenchmarkQuery(101),
	}
	benchmarkPublicProductionShape(b, index, queries[:], len(constraints), 0)
}

// Each worker owns a 20-condition request and its destination buffers.
// M1 Max, Go 1.27.3, CPU=1, 10x smoke
// 1530983 ns/op, 800522 B/op, 713 allocs/op. See docs/production-public-benchmark.md.
func BenchmarkProductionShapeParallelBatch100(b *testing.B) {
	const (
		workers           = 5
		searchesPerWorker = 20
		searchesPerBatch  = workers * searchesPerWorker
	)
	type job struct {
		queries []productionBenchmarkConstraint
		done    *sync.WaitGroup
	}

	constraints, ids := productionBenchmarkData()
	index, err := ruleix.New[productionBenchmarkConstraint, productionBenchmarkID](
		productionBenchmarkSchema(),
	).Build(ruleix.Zip(constraints, ids))
	if err != nil {
		b.Fatal(err)
	}

	queries := make([]productionBenchmarkConstraint, searchesPerBatch)
	for i := range queries {
		queries[i] = productionBenchmarkQuery(100 + i%2)
	}

	jobs := make([]chan job, workers)
	var workersDone sync.WaitGroup
	workersDone.Add(workers)
	for worker := range workers {
		jobs[worker] = make(chan job, 1)
		go func(jobs <-chan job) {
			defer workersDone.Done()
			found := make([][]productionBenchmarkID, searchesPerWorker)
			for work := range jobs {
				for i := range found {
					found[i] = found[i][:0]
				}
				index.Search(work.queries, found)
				work.done.Done()
			}
		}(jobs[worker])
	}
	defer func() {
		for _, workerJobs := range jobs {
			close(workerJobs)
		}
		workersDone.Wait()
	}()

	b.ReportAllocs()
	b.ReportMetric(searchesPerBatch, "searches/op")
	b.ResetTimer()
	for range b.N {
		var batchDone sync.WaitGroup
		batchDone.Add(workers)
		for worker, workerJobs := range jobs {
			from := worker * searchesPerWorker
			workerJobs <- job{
				queries: queries[from : from+searchesPerWorker],
				done:    &batchDone,
			}
		}
		batchDone.Wait()
	}
	b.StopTimer()
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*searchesPerBatch), "ns/search")
}

func BenchmarkProductionShapeBuild(b *testing.B) {
	constraints, ids := productionBenchmarkData()
	builder := ruleix.New[productionBenchmarkConstraint, productionBenchmarkID](productionBenchmarkSchema())
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		index, err := builder.Build(ruleix.Zip(constraints, ids))
		if err != nil {
			b.Fatal(err)
		}
		productionBenchmarkIndexResult = index
	}
	b.ReportMetric(productionBenchmarkEntries, "entries/op")
}

// BenchmarkProductionShapeRetainedMemory measures the live heap owned by a
// completed index rather than the allocation traffic reported by B/op. Run it
// with a fixed iteration count so all indexes can remain live until the final
// heap sample, for example:
//
//	go test -run '^$' -bench '^BenchmarkProductionShapeRetainedMemory$' -benchtime=5x -count=5
func BenchmarkProductionShapeRetainedMemory(b *testing.B) {
	constraints, ids := productionBenchmarkData()
	benchmarkProductionRetainedMemory(b, constraints, ids)
}

// BenchmarkProductionShapeShuffledRetainedMemory removes insertion-order
// locality while preserving the same production field distribution.
func BenchmarkProductionShapeShuffledRetainedMemory(b *testing.B) {
	constraints, ids := productionBenchmarkData()
	state := uint64(0x9e3779b97f4a7c15)
	for i := len(constraints) - 1; i > 0; i-- {
		state = state*6364136223846793005 + 1442695040888963407
		j := int(state % uint64(i+1))
		constraints[i], constraints[j] = constraints[j], constraints[i]
		ids[i], ids[j] = ids[j], ids[i]
	}
	benchmarkProductionRetainedMemory(b, constraints, ids)
}

func benchmarkProductionRetainedMemory(
	b *testing.B,
	constraints []productionBenchmarkConstraint,
	ids []productionBenchmarkID,
) {
	builder := ruleix.New[productionBenchmarkConstraint, productionBenchmarkID](productionBenchmarkSchema())
	// Prime reusable Builder hints before the baseline so their retained memory
	// is not incorrectly attributed to the measured indexes.
	if _, err := builder.Build(ruleix.Zip(constraints, ids)); err != nil {
		b.Fatal(err)
	}
	indexes := make([]*ruleix.Index[productionBenchmarkConstraint, productionBenchmarkID], b.N)

	runtime.GC()
	runtime.GC() // A second cycle also drops objects retained by sync.Pool.
	before := heapAlloc()

	b.ResetTimer()
	for i := range b.N {
		index, err := builder.Build(ruleix.Zip(constraints, ids))
		if err != nil {
			b.Fatal(err)
		}
		indexes[i] = index
	}
	b.StopTimer()

	runtime.GC()
	runtime.GC()
	after := heapAlloc()
	runtime.KeepAlive(constraints)
	runtime.KeepAlive(ids)
	runtime.KeepAlive(builder)
	runtime.KeepAlive(indexes)

	var retained uint64
	if after > before {
		retained = after - before
	}
	perIndex := float64(retained) / float64(b.N)
	b.ReportMetric(perIndex, "retained-B/index")
	b.ReportMetric(perIndex/float64(len(constraints)), "retained-B/ID")
}

func heapAlloc() uint64 {
	var statistics runtime.MemStats
	runtime.ReadMemStats(&statistics)
	return statistics.HeapAlloc
}
