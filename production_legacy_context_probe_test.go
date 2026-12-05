package ruleix_test

import (
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/typomaker/ruleix"
	"runtime"
	"testing"
)

// Internal lifetime diagnostics only. Public request performance is measured by
// BenchmarkProductionBatch; these probes intentionally retain private contexts.
func searchProductionDumpOffers(
	local *ruleix.TestContext[productionDumpConstraint, uuid.UUID],
	request []productionDumpConstraint,
	visit func(int, []uuid.UUID),
) {
	var matches []uuid.UUID
	for i, offer := range request {
		matches = matches[:0]
		local.SearchOne(offer, &matches)
		if visit != nil {
			visit(i, matches)
		}
	}
}

// Keep each Local live until measurement ends so every request acquires fresh
// storage. On Apple M1 Max, Go 1.27.3, GOMAXPROCS=1, two 1000x samples
// measured 51.89 µs, 3,829 B, and 26 allocs per request.
func BenchmarkLegacyProductionDumpFreshLocal100(b *testing.B) {
	benchmarkProductionDumpFreshLocal(b, false)
}

// Keep the search contexts alive over the final heap sample. The 409a51b
// baseline and the candidate measured 4,355 and 3,427 B per Local at
// 1000x on Apple M1 Max, Go 1.27.3, GOMAXPROCS=1.
func BenchmarkLegacyProductionDumpLocalRetainedProbe(b *testing.B) {
	benchmarkProductionDumpFreshLocal(b, true)
}

func benchmarkProductionDumpFreshLocal(b *testing.B, retained bool) {
	rows, ids := loadProductionDumpBenchmark(b)
	index, err := ruleix.New[productionDumpConstraint, uuid.UUID](productionDumpSchema()).Build(ruleix.Zip(rows, ids))
	require.NoError(b, err)
	requests := productionDumpRequests(rows, 64)
	require.Len(b, requests, 64)
	locals := make([]*ruleix.TestContext[productionDumpConstraint, uuid.UUID], b.N)
	var before uint64
	if retained {
		runtime.GC()
		runtime.GC()
		before = heapAlloc()
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := range locals {
		local := index.TestLocal()
		searchProductionDumpOffers(local, requests[i%len(requests)], nil)
		locals[i] = local
	}
	b.StopTimer()
	if retained {
		runtime.GC()
		runtime.GC()
		after := heapAlloc()
		runtime.KeepAlive(index)
		runtime.KeepAlive(requests)
		b.ReportMetric(float64(int64(after)-int64(before))/float64(b.N), "retained-B/Local")
	}
	for _, local := range locals {
		local.Close()
	}
}
