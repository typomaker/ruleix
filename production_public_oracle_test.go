package ruleix_test

import (
	"slices"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/typomaker/ruleix"
)

// Customer grouping only accelerates this independent scan of original rows.
// It does not use index postings, estimates, caches or another search method.
type productionScanOracle struct {
	rows   []productionDumpConstraint
	ids    []uuid.UUID
	buyers map[uuid.UUID][]int
	ranks  map[uuid.UUID]int
}

func newProductionScanOracle(rows []productionDumpConstraint, ids []uuid.UUID) productionScanOracle {
	oracle := productionScanOracle{rows, ids, make(map[uuid.UUID][]int), make(map[uuid.UUID]int)}
	for i, row := range rows {
		oracle.buyers[row.CustomerUUID] = append(oracle.buyers[row.CustomerUUID], i)
		if _, exists := oracle.ranks[ids[i]]; !exists {
			oracle.ranks[ids[i]] = i
		}
	}
	return oracle
}

func (o productionScanOracle) matches(query productionDumpConstraint) []uuid.UUID {
	var found []uuid.UUID
	seen := make(map[uuid.UUID]bool)
	for _, i := range o.buyers[query.CustomerUUID] {
		row := o.rows[i]
		if row.productionDumpOffer != query.productionDumpOffer ||
			row.Activity.since.After(query.Activity.since) || row.Activity.until.Before(query.Activity.until) ||
			row.SlotTime.since.After(query.SlotTime.since) || row.SlotTime.until.Before(query.SlotTime.until) {
			continue
		}
		if !seen[o.ids[i]] {
			seen[o.ids[i]] = true
			found = append(found, o.ids[i])
		}
	}
	slices.SortFunc(found, func(a, b uuid.UUID) int { return o.ranks[a] - o.ranks[b] })
	return found
}

func checkPublicProductionSearch(
	t testing.TB, index *ruleix.Index[productionDumpConstraint, uuid.UUID],
	oracle productionScanOracle, request []productionDumpConstraint,
) [][]uuid.UUID {
	t.Helper()
	sentinel := uuid.MustParse("ffffffff-ffff-ffff-ffff-fffffffffffe")
	found := make([][]uuid.UUID, len(request))
	want := make([][]uuid.UUID, len(request))
	anyMatch := false
	for i, query := range request {
		if i%2 == 0 {
			found[i] = []uuid.UUID{sentinel}
			want[i] = []uuid.UUID{sentinel}
		}
		matches := oracle.matches(query)
		anyMatch = anyMatch || len(matches) != 0
		want[i] = append(want[i], matches...)
	}
	require.Equal(t, anyMatch, index.Search(request, found), "Search return value")
	require.Equal(t, want, found, "ordered results, multiplicity and destination prefixes")
	return found
}
