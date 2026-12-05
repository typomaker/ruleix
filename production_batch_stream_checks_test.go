package ruleix_test

import (
	"encoding/binary"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/typomaker/ruleix"
)

func productionStreamFixture() ([]productionDumpConstraint, []uuid.UUID) {
	at := time.Date(2026, 11, 17, 12, 0, 0, 0, time.UTC)
	var rows []productionDumpConstraint
	var ids []uuid.UUID
	for buyer := range 3 {
		var customer uuid.UUID
		customer[15] = byte(buyer + 1)
		for slot := range 8 {
			var store uuid.UUID
			store[15] = byte(slot%2 + 11)
			start := at.Add(time.Duration(slot) * time.Hour)
			rows = append(rows, productionDumpConstraint{
				productionDumpOffer: productionDumpOffer{store, "Tuesday", "planned"},
				CustomerUUID:        customer, Activity: productionDumpRange{at, at.Add(24 * time.Hour)},
				SlotTime: productionDumpRange{start, start.Add(time.Hour)},
			})
			var id uuid.UUID
			binary.BigEndian.PutUint64(id[8:], uint64(100-len(rows)))
			ids = append(ids, id)
		}
	}
	// Duplicate rows/IDs must not duplicate results; UUID order differs from
	// first-insertion order, so sorting UUIDs cannot satisfy the oracle.
	rows = append(rows, rows[0], rows[1])
	ids = append(ids, ids[0], ids[1])
	return rows, ids
}

func TestProductionFreshStreamAndPublicSearch(t *testing.T) {
	rows, ids := productionStreamFixture()
	bank := productionDumpRequests(rows, 3)
	require.Len(t, bank, 3)
	a := newProductionRequestStream(t, bank, true)
	b := newProductionRequestStream(t, bank, true)
	oracle := newProductionScanOracle(rows, ids)
	index, err := ruleix.New[productionDumpConstraint, uuid.UUID](productionDumpSchema()).Build(ruleix.Zip(rows, ids))
	require.NoError(t, err)
	request := make([]productionDumpConstraint, 100)
	same := make([]productionDumpConstraint, 100)
	observed := make(map[productionDumpConstraint]bool)
	for _, queries := range bank {
		for _, query := range queries {
			observed[query] = true
		}
	}
	for n := range 1024 {
		a.fill(t, request)
		b.fill(t, same)
		require.Equal(t, request, same, "deterministic request %d", n)
		checkProductionDumpRequest(t, request)
		for _, query := range request {
			require.True(t, observed[query], "fresh stream invented a field value")
		}
		if n < 32 {
			checkPublicProductionSearch(t, index, oracle, request)
		}
	}
	require.Len(t, a.seen, 1024, "complete requests must not repeat")
	repeated := newProductionRequestStream(t, bank, false)
	request = request[:len(bank[0])]
	for n := range 2 * len(bank) {
		repeated.fill(t, request)
		require.Equal(t, bank[n%len(bank)], request[:len(bank[0])])
	}
}

func TestProductionPublicOracleBoundariesAndEmptyCalls(t *testing.T) {
	rows, ids := productionStreamFixture()
	index, err := ruleix.New[productionDumpConstraint, uuid.UUID](productionDumpSchema()).Build(ruleix.Zip(rows, ids))
	require.NoError(t, err)
	oracle := newProductionScanOracle(rows, ids)
	query := productionDumpRequests(rows, 1)[0][0]
	queries := []productionDumpConstraint{query}
	for _, point := range []time.Time{rows[0].SlotTime.since, rows[0].SlotTime.until} {
		boundary := query
		boundary.SlotTime = productionDumpRange{point, point}
		queries = append(queries, boundary)
	}
	absent := query
	absent.CustomerUUID = uuid.Nil
	queries = append(queries, absent)
	outside := query
	after := rows[0].Activity.until.Add(time.Second)
	outside.Activity = productionDumpRange{after, after}
	queries = append(queries, outside)
	checkPublicProductionSearch(t, index, oracle, queries)
	checkPublicProductionSearch(t, index, oracle, queries[3:])
	checkPublicProductionSearch(t, index, oracle, nil)
	// The first query matches its duplicated source row exactly once.
	require.Len(t, oracle.matches(query), 1)
}
