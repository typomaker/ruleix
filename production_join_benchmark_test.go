package ruleix_test

import (
	"testing"

	"github.com/typomaker/ruleix"
)

const productionJoinQueryCount = 100

func productionJoinQueries() []productionBenchmarkConstraint {
	dimensions := [...]int{5, 5, 2, 2}
	coordinates := make([]int, len(dimensions))
	queries := make([]productionBenchmarkConstraint, 0, productionJoinQueryCount)
	var visit func(int, bool)
	visit = func(dimension int, reverse bool) {
		if dimension == len(dimensions) {
			query := productionBenchmarkQuery(100 + coordinates[0])
			query.platform = &productionBenchmarkPlatform{
				name: "paa", version: &productionBenchmarkVersion{major: 1 + coordinates[1]},
			}
			query.slotType = ptr(uint8(1 + coordinates[2]))
			query.dbs = ptr(coordinates[3] == 0)
			queries = append(queries, query)
			return
		}
		for offset := range dimensions[dimension] {
			coordinate := offset
			if reverse {
				coordinate = dimensions[dimension] - 1 - offset
			}
			coordinates[dimension] = coordinate
			childReverse := coordinate%2 == 1
			if reverse {
				childReverse = !childReverse
			}
			visit(dimension+1, childReverse)
		}
	}
	visit(0, false)
	return queries
}

func TestProductionJoinQueriesFollowSingleDimensionSteps(t *testing.T) {
	queries := productionJoinQueries()
	if len(queries) != productionJoinQueryCount {
		t.Fatalf("query count = %d, want %d", len(queries), productionJoinQueryCount)
	}
	for index := 1; index < len(queries); index++ {
		previous, current := queries[index-1], queries[index]
		changes := 0
		if !previous.activity.since.Equal(current.activity.since) {
			changes++
		}
		if previous.platform.version.major != current.platform.version.major {
			changes++
		}
		if *previous.slotType != *current.slotType {
			changes++
		}
		if *previous.dbs != *current.dbs {
			changes++
		}
		if changes != 1 {
			t.Fatalf("queries %d and %d change %d dimensions, want 1", index-1, index, changes)
		}
	}
}

// Each operation covers the entire Cartesian sequence in the same order.
// M1 Max, Go 1.27.3, CPU=1, 10x smoke (Batch=100)
// 1430079 ns/op, 626769 B/op, 2141 allocs/op. See docs/production-public-benchmark.md.
func BenchmarkProductionJoin(b *testing.B) {
	constraints, ids := productionBenchmarkData()
	index, err := ruleix.New[productionBenchmarkConstraint, productionBenchmarkID](
		productionBenchmarkSchema(),
	).Build(ruleix.Zip(constraints, ids))
	if err != nil {
		b.Fatal(err)
	}
	queries := productionJoinQueries()
	benchmarkSearchRequests(b, index, queries)
}
