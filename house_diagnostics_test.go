package ruleix_test

import (
	"fmt"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/typomaker/ruleix"
)

func TestHouseRadiusFixture(t *testing.T) {
	id := func(i byte) uuid.UUID { return uuid.UUID{i} }
	span := productionDumpRange{time.Unix(1, 0), time.Unix(50, 0)}
	r := productionDumpConstraint{
		productionDumpOffer: productionDumpOffer{id(10), "mon", "fast"}, Activity: span, SlotTime: span}
	rows := slices.Repeat([]productionDumpConstraint{r}, 7)
	ids := []uuid.UUID{id(20), id(20), id(20), id(21), id(22), id(23), id(24)}
	for i, b := range []byte{1, 2, 3, 1, 2, 4, 5} {
		rows[i].CustomerUUID = id(b)
	}
	rows[4].SlotDay = "tue"
	rows[5].SlotTime.until = time.Unix(35, 0)
	rows[6].StoreUUID = id(11)
	f := makeHouseRadiusFixture(rows, ids, 2)
	require.Equal(t, f, makeHouseRadiusFixture(rows, ids, 2))
	require.Equal(t, []int{1, 1, 1, 1, 1}, f.occupancy)
	require.Len(t, f.rows, 7)
	require.Equal(t, ids, f.ids)
	ix, err := ruleix.New[houseRadiusRow, uuid.UUID](houseRadiusSchema()).Build(ruleix.Zip(f.rows, f.ids))
	require.NoError(t, err)
	q := make([]houseRadiusRow, len(rows)+1)
	f.project(q, rows)
	q[len(rows)] = q[0]
	q[len(rows)].Point = ruleix.GeoPoint{}
	dst := make([][]uuid.UUID, len(q))
	require.True(t, ix.Search(q, dst))
	require.Equal(t, []uuid.UUID{id(20), id(21)}, dst[0])
	require.Equal(t, []uuid.UUID{id(20)}, dst[2])
	require.Equal(t, []uuid.UUID{id(20)}, dst[1])
	require.Equal(t, []uuid.UUID{id(22)}, dst[4])
	require.Empty(t, dst[len(rows)])
}

func TestHouseRadiusDump(t *testing.T) {
	if os.Getenv("RULEIX_PRODUCTION_DUMP") == "" {
		t.Skip("set RULEIX_PRODUCTION_DUMP to verify house coverage")
	}
	rows, ids := loadProductionDumpBenchmarkTB(t)
	bank := productionBatchRequests(t, rows, ids, "mixed")
	original := newProductionScanOracle(rows, ids)
	ix, err := ruleix.New[productionDumpConstraint, uuid.UUID](productionDumpSchema()).Build(ruleix.Zip(rows, ids))
	require.NoError(t, err)
	var anchors, eligible, hits, matches int
	for _, req := range bank {
		_, n := ruleix.HousePlanForTest(ix, req)
		anchors += n
		eligible += len(original.buyers[req[0].CustomerUUID]) * len(req)
		for i, result := range checkPublicProductionSearch(t, ix, original, req) {
			// The oracle adds a sentinel to exercise append semantics.
			if i%2 == 0 {
				result = result[1:]
			}
			if len(result) > 0 {
				hits++
				matches += len(result)
			}
		}
	}
	t.Logf("UUID rows=%d buyers=%d modifiers=%d anchors=%d eligible=%d hits=%d matches=%d",
		len(rows), len(original.buyers), len(original.ranks), anchors, eligible, hits, matches)
	for _, size := range houseSizes {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			f := makeHouseRadiusFixture(rows, ids, size)
			links, largest := f.checkHomes(t, rows, ids, size)
			require.Equal(t, eligibleLinks(original), links)
			ix, err := ruleix.New[houseRadiusRow, uuid.UUID](houseRadiusSchema()).Build(ruleix.Zip(f.rows, f.ids))
			require.NoError(t, err)
			var total houseCounts
			for _, req := range bank {
				total.verify(t, &f, ix, original, req)
			}
			t.Logf("size=%d homes=%d rows=%d links=%d maxHomesPerID=%d plan=%s anchors=%d eligible=%d hits=%d matches=%d",
				size, len(f.centers), len(f.rows), links, largest, total.plan,
				total.anchors, total.eligible, total.hits, total.matches)
		})
	}
}

// Prove that the pinned dump has one non-geographic tuple per ID and that
// every original row is represented by its own home's circle.
func (f *houseRadiusFixture) checkHomes(
	t *testing.T, rows []productionDumpConstraint, ids []uuid.UUID, size int) (int, int) {
	t.Helper()
	require.Len(t, f.home, len(f.buyers))
	for i, p := range f.centers {
		require.Positive(t, f.occupancy[i])
		require.LessOrEqual(t, f.occupancy[i], size)
		for _, other := range f.centers[:i] {
			if houseDistance(p, other) <= 2*houseMeters {
				t.Fatal("overlapping homes")
			}
		}
	}
	byID := make(map[uuid.UUID]map[ruleix.GeoPoint]bool)
	tuples := make(map[uuid.UUID]houseRadiusRow)
	for i, row := range f.rows {
		id := f.ids[i]
		if byID[id] == nil {
			byID[id] = make(map[ruleix.GeoPoint]bool)
		}
		if byID[id][row.Point] {
			t.Fatal("duplicate house for modifier")
		}
		byID[id][row.Point] = true
		row.Point = ruleix.GeoPoint{}
		if prev, ok := tuples[id]; ok && prev != row {
			t.Fatal("multiple non-geographic tuples for one modifier")
		}
		tuples[id] = row
	}
	var largest, links int
	for i, r := range rows {
		h, ok := f.home[r.CustomerUUID]
		if !ok || !byID[ids[i]][f.centers[h]] || houseDistance(f.buyers[r.CustomerUUID], f.centers[h]) > houseMeters {
			t.Fatal("original buyer lost eligibility")
		}
		if tuples[ids[i]] != (houseRadiusRow{r.productionDumpOffer, r.Activity, r.SlotTime, ruleix.GeoPoint{}, houseMeters}) {
			t.Fatal("changed non-geographic constraint")
		}
	}
	counts := make(map[ruleix.GeoPoint]int)
	for i, c := range f.centers {
		counts[c] = f.occupancy[i]
	}
	for _, houses := range byID {
		largest = max(largest, len(houses))
		for center := range houses {
			links += counts[center]
		}
	}
	require.Greater(t, largest, 1)
	return links, largest
}

type houseCounts struct {
	plan                             string
	anchors, eligible, hits, matches int
}

// One point per request. Scan all circles once by great-circle distance,
// then scan the qualifying rows for each offer in original modifier order.
func (c *houseCounts) verify(t *testing.T, f *houseRadiusFixture, ix *ruleix.Index[houseRadiusRow, uuid.UUID],
	original productionScanOracle, req []productionDumpConstraint) {
	t.Helper()
	q := make([]houseRadiusRow, len(req))
	f.project(q, req)
	var n int
	c.plan, n = ruleix.HousePlanForTest(ix, q)
	c.anchors += n
	var eligible []int
	for i, r := range f.rows {
		if houseDistance(r.Point, q[0].Point) <= r.Meters {
			eligible = append(eligible, i)
		}
	}
	c.eligible += len(eligible) * len(q)
	dst := make([][]uuid.UUID, len(q))
	found := ix.Search(q, dst)
	anyHit := false
	for i, v := range q {
		require.Equal(t, q[0].Point, v.Point)
		var want []uuid.UUID
		for _, j := range eligible {
			r := f.rows[j]
			if r.productionDumpOffer == v.productionDumpOffer && !r.Activity.since.After(v.Activity.since) &&
				!r.Activity.until.Before(v.Activity.until) && !r.SlotTime.since.After(v.SlotTime.since) &&
				!r.SlotTime.until.Before(v.SlotTime.until) {
				want = append(want, f.ids[j])
			}
		}
		slices.SortFunc(want, func(a, b uuid.UUID) int { return original.ranks[a] - original.ranks[b] })
		require.True(t, slices.Equal(want, dst[i]), "offer %d expected %d matches, got %d", i, len(want), len(dst[i]))
		require.Len(t, slices.Compact(dst[i]), len(want))
		require.True(t, slices.Equal(original.matches(req[i]), dst[i]), "UUID mismatch at offer %d", i)
		if len(want) > 0 {
			c.hits++
			c.matches += len(want)
			anyHit = true
		}
	}
	require.Equal(t, anyHit, found)
}

func eligibleLinks(o productionScanOracle) int {
	n := 0
	for _, positions := range o.buyers {
		seen := make(map[uuid.UUID]bool)
		for _, j := range positions {
			seen[o.ids[j]] = true
		}
		n += len(seen)
	}
	return n
}

func TestHouseGroups(t *testing.T) {
	id := func(n byte) uuid.UUID { return uuid.UUID{n} }
	a := productionDumpConstraint{productionDumpOffer: productionDumpOffer{id(10), "mon", "fast"}}
	b := a
	b.StoreUUID = id(11)
	var rows []productionDumpConstraint
	var ids []uuid.UUID
	add := func(buyer, modifier byte, row productionDumpConstraint) {
		row.CustomerUUID = id(buyer)
		rows = append(rows, row)
		ids = append(ids, id(modifier))
	}
	// Order and duplicate rows do not change a buyer's profile.
	add(1, 20, a)
	add(1, 21, b)
	add(2, 21, b)
	add(2, 20, a)
	add(2, 20, a)
	add(3, 20, a)
	add(3, 21, b)
	for i, change := range []func(*productionDumpConstraint){
		func(r *productionDumpConstraint) { r.StoreUUID = id(12) },
		func(r *productionDumpConstraint) { r.SlotDay = "tue" },
		func(r *productionDumpConstraint) { r.SlotType = "slow" },
		func(r *productionDumpConstraint) { r.Activity.until = time.Unix(1, 0) },
		func(r *productionDumpConstraint) { r.SlotTime.since = time.Unix(1, 0) },
	} {
		r := a
		change(&r)
		add(byte(i+4), 20, r)
		add(byte(i+4), 21, b)
	}
	add(9, 22, a)
	add(9, 21, b)
	f := makeHouseRadiusFixture(rows, ids, 2)
	require.Len(t, f.centers, 8)
	require.Equal(t, f.home[id(1)], f.home[id(2)])
	require.NotEqual(t, f.home[id(1)], f.home[id(3)])
	require.Len(t, f.rows, 16)
	require.Len(t, makeHouseRadiusFixture(rows, ids, 50).centers, 7)
}

// The exhaustive mode replays exactly the timed streams, outside the timer.
// The default covers every source offer, including the absent-key cohorts.
func TestHouseRadiusFreshParity(t *testing.T) {
	if os.Getenv("RULEIX_PRODUCTION_DUMP") == "" {
		t.Skip("set RULEIX_PRODUCTION_DUMP to compare ordered results")
	}
	rows, ids := loadProductionDumpBenchmarkTB(t)
	original, err := ruleix.New[productionDumpConstraint, uuid.UUID](productionDumpSchema()).Build(ruleix.Zip(rows, ids))
	require.NoError(t, err)
	f := makeHouseRadiusFixture(rows, ids, 50)
	geo, err := ruleix.New[houseRadiusRow, uuid.UUID](houseRadiusSchema()).Build(ruleix.Zip(f.rows, f.ids))
	require.NoError(t, err)
	full := os.Getenv("RULEIX_HOUSE_FULL") == "1"
	for _, mode := range houseCohorts {
		bank := productionBatchRequests(t, rows, ids, mode)
		stream := newProductionRequestStream(t, bank, full)
		count := len(bank)
		if full {
			count = 10000
		}
		raw := make([]productionDumpConstraint, productionDumpOffersPerRequest)
		q := make([]houseRadiusRow, len(raw))
		want, got := make([][]uuid.UUID, len(q)), make([][]uuid.UUID, len(q))
		for j := range count {
			stream.fill(t, raw)
			f.project(q, raw)
			for i := range q {
				want[i], got[i] = want[i][:0], got[i][:0]
			}
			if original.Search(raw, want) != geo.Search(q, got) || !slices.EqualFunc(want, got, slices.Equal[[]uuid.UUID]) {
				t.Fatalf("UUID and radius results differ for %s request %d", mode, j)
			}
		}
		t.Logf("%s: %d matching requests", mode, count)
	}
}
