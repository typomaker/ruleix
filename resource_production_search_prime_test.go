package ruleix_test

import (
	"os"
	"testing"

	"github.com/typomaker/ruleix"
)

// Prime the reader-only control with the same replacements as the contention
// fixture. This checks the published layout after mutation without a writer.
func primeResourceProductionSearch(b *testing.B,
	ix *ruleix.Index[productionBenchmarkConstraint, productionBenchmarkID],
	rows []productionBenchmarkConstraint, ids []productionBenchmarkID,
) {
	if os.Getenv("RULEIX_RESOURCE_PRIME_UPDATES") != "1" {
		return
	}
	b.Helper()
	base := rows[0].activity.since
	ranges := [2]productionBenchmarkTimeRange{
		{base.AddDate(4, 0, 0), base.AddDate(4, 0, 2)},
		{base.AddDate(5, 0, 0), base.AddDate(5, 0, 2)},
	}
	patch := make([][]productionBenchmarkConstraint, 16)
	for i := range patch {
		patch[i] = []productionBenchmarkConstraint{rows[i]}
	}
	for n := range 32 {
		for i := range patch {
			patch[i][0].activity = &ranges[n%2]
		}
		if err := ix.Upsert(ids[:len(patch)], patch); err != nil {
			b.Fatal(err)
		}
	}
}
