package ruleix_test

import (
	"cmp"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/typomaker/ruleix"
)

// A store owns one circle, shared by every modifier and time slot. Neither
// the stored rule nor the query carries a buyer ID into the index.
type storeRadiusRow struct {
	productionDumpOffer
	Activity, SlotTime productionDumpRange
	Point              ruleix.GeoPoint
	Meters             float64
}

type storeCircle struct {
	center ruleix.GeoPoint
	meters float64
}

type storeRadiusFixture struct {
	rows   []storeRadiusRow
	ids    []uuid.UUID
	buyers map[uuid.UUID]ruleix.GeoPoint
	stores map[uuid.UUID]storeCircle
}

// Independent great-circle distance for fixture calibration and scan checks.
func storeDistance(a, b ruleix.GeoPoint) float64 {
	const rad = math.Pi / 180
	x, y := math.Sin((a.Lat-b.Lat)*rad/2), math.Sin((a.Lon-b.Lon)*rad/2)
	h := x*x + math.Cos(a.Lat*rad)*math.Cos(b.Lat*rad)*y*y
	return 2 * 6371008.8 * math.Asin(math.Sqrt(min(1, h)))
}

// The snapshot contains no coordinates. Place buyers and stores in the same
// synthetic city in first-appearance order, then put the radius between
// neighbors k and k+1, where k is that store's distinct buyer count.
func makeStoreRadiusFixture(rows []productionDumpConstraint, ids []uuid.UUID) storeRadiusFixture {
	f := storeRadiusFixture{buyers: make(map[uuid.UUID]ruleix.GeoPoint), stores: make(map[uuid.UUID]storeCircle)}
	rng := rand.New(rand.NewPCG(1234, 7919))
	point := func() ruleix.GeoPoint {
		return ruleix.GeoPoint{Lat: 55.7 + rng.Float64()*.12, Lon: 37.5 + rng.Float64()*.21}
	}
	membership := make(map[uuid.UUID]map[uuid.UUID]struct{})
	for _, row := range rows {
		if _, ok := f.buyers[row.CustomerUUID]; !ok {
			f.buyers[row.CustomerUUID] = point()
		}
		if membership[row.StoreUUID] == nil {
			membership[row.StoreUUID] = make(map[uuid.UUID]struct{})
			f.stores[row.StoreUUID] = storeCircle{center: point()}
		}
		membership[row.StoreUUID][row.CustomerUUID] = struct{}{}
	}
	distances := make([]float64, 0, len(f.buyers))
	for store, members := range membership {
		circle := f.stores[store]
		distances = distances[:0]
		for _, buyer := range f.buyers {
			distances = append(distances, storeDistance(circle.center, buyer))
		}
		slices.Sort(distances)
		k := len(members)
		circle.meters = distances[k-1] + 1
		if k < len(distances) {
			circle.meters = (distances[k-1] + distances[k]) / 2
		}
		f.stores[store] = circle
	}
	f.collapse(rows, ids)
	return f
}

func (f *storeRadiusFixture) collapse(rows []productionDumpConstraint, ids []uuid.UUID) {
	type key struct {
		id             uuid.UUID
		offer          productionDumpOffer
		activity, slot productionDumpRange
	}
	seen := make(map[key]struct{})
	for i, r := range rows {
		k := key{ids[i], r.productionDumpOffer, r.Activity, r.SlotTime}
		if _, exists := seen[k]; exists {
			continue
		}
		seen[k] = struct{}{}
		circle := f.stores[r.StoreUUID]
		f.rows = append(f.rows, storeRadiusRow{r.productionDumpOffer, r.Activity, r.SlotTime, circle.center, circle.meters})
		f.ids = append(f.ids, ids[i])
	}
}

func (f *storeRadiusFixture) project(dst []storeRadiusRow, src []productionDumpConstraint) {
	for i, row := range src {
		// The absent-customer control maps to (0,0), outside every circle.
		dst[i] = storeRadiusRow{row.productionDumpOffer, row.Activity, row.SlotTime, f.buyers[row.CustomerUUID], 0}
	}
}

// Mirror all other production operands, including absent fields.
func storeRadiusBetween(
	get func(storeRadiusRow) productionDumpRange,
) ruleix.Rule[storeRadiusRow] {
	return ruleix.Between(
		func(c storeRadiusRow) (time.Time, bool) { return get(c).since.Truncate(time.Second), true },
		func(c storeRadiusRow) (time.Time, bool) { return get(c).until.Truncate(time.Second), true },
		time.Time.Compare,
	)
}

func storeRadiusAbsent[V any](storeRadiusRow) (V, bool) {
	var zero V
	return zero, false
}

func storeRadiusSchema() ruleix.Rule[storeRadiusRow] {
	return ruleix.All(
		storeRadiusBetween(func(c storeRadiusRow) productionDumpRange { return c.Activity }),
		ruleix.CompareBy(storeRadiusAbsent[int], storeRadiusAbsent[ruleix.Operator], cmp.Compare[int]),
		storeRadiusBetween(func(c storeRadiusRow) productionDumpRange { return c.SlotTime }),
		ruleix.WithinRadiusBy(
			func(c storeRadiusRow) (ruleix.GeoPoint, bool) { return c.Point, true },
			func(c storeRadiusRow) (float64, bool) { return c.Meters, true },
		),
		ruleix.Include(storeRadiusAbsent[uuid.UUID]), // CustomerUUIDNot
		ruleix.Include(storeRadiusAbsent[string]),    // CustomerSegment
		ruleix.Include(storeRadiusAbsent[string]),    // CustomerSegmentNot
		ruleix.Include(storeRadiusAbsent[bool]),      // CustomerFraud
		ruleix.Include(func(c storeRadiusRow) (uuid.UUID, bool) { return c.StoreUUID, true }),
		ruleix.Include(storeRadiusAbsent[uuid.UUID]), // StoreUUIDNot
		ruleix.Include(storeRadiusAbsent[int]),       // DeliveryAreaID
		ruleix.Include(storeRadiusAbsent[int]),       // RegionID
		ruleix.Include(storeRadiusAbsent[int]),       // RegionIDNot
		ruleix.Include(storeRadiusAbsent[uuid.UUID]), // RetailerUUID
		ruleix.Include(storeRadiusAbsent[uuid.UUID]), // RetailerUUIDNot
		ruleix.Include(storeRadiusAbsent[string]),    // Vertical
		ruleix.Include(storeRadiusAbsent[string]),    // VerticalNot
		ruleix.Include(func(c storeRadiusRow) (string, bool) { return c.SlotType, true }),
		ruleix.Include(func(c storeRadiusRow) (string, bool) { return c.SlotDay, true }),
		ruleix.All(
			ruleix.Include(storeRadiusAbsent[string]), // Platform.Name
			ruleix.CompareBy(storeRadiusAbsent[[3]int], storeRadiusAbsent[ruleix.Operator], compareProductionDumpVersion),
		),
		ruleix.Include(storeRadiusAbsent[bool]),      // DBS
		ruleix.Include(storeRadiusAbsent[string]),    // MarketType
		ruleix.Include(storeRadiusAbsent[[2]string]), // ABTest
		ruleix.Include(storeRadiusAbsent[[2]string]), // ABTestNot
	)
}

func TestStoreRadiusFixture(t *testing.T) {
	id := func(i byte) uuid.UUID { return uuid.UUID{i} }
	a := productionDumpRange{time.Unix(1, 0), time.Unix(50, 0)}
	r := productionDumpConstraint{productionDumpOffer: productionDumpOffer{id(10), "mon", "fast"},
		Activity: a, SlotTime: a}
	rows := slices.Repeat([]productionDumpConstraint{r}, 6)
	for i := range rows {
		rows[i].CustomerUUID = id(byte(i + 1))
	}
	rows[2].SlotDay = "tue"
	rows[3].Activity.since = time.Unix(2, 0)
	rows[4].StoreUUID = id(11)
	rows[5].SlotTime.until = time.Unix(30, 0)
	ids := []uuid.UUID{id(20), id(20), id(21), id(22), id(23), id(24)}
	f := makeStoreRadiusFixture(rows, ids)
	require.Equal(t, makeStoreRadiusFixture(rows, ids), f)
	require.Equal(t, ids[1:], f.ids)
	for store, want := range map[uuid.UUID]int{id(10): 5, id(11): 1} {
		circle := f.stores[store]
		n := 0
		for _, p := range f.buyers {
			if storeDistance(p, circle.center) <= circle.meters {
				n++
			}
		}
		require.Equal(t, want, n)
	}
	ix, err := ruleix.New[storeRadiusRow, uuid.UUID](storeRadiusSchema()).Build(ruleix.Zip(f.rows, f.ids))
	require.NoError(t, err)
	q := make([]storeRadiusRow, len(rows))
	f.project(q, rows)
	for i := range q {
		q[i].StoreUUID = id(10)
		q[i].SlotDay = "mon"
		q[i].Activity = a
		q[i].SlotTime = a
	}
	dst := make([][]uuid.UUID, len(q))
	require.True(t, ix.Search(q, dst))
	for i, row := range q {
		if storeDistance(row.Point, f.stores[id(10)].center) <= f.stores[id(10)].meters {
			require.Equal(t, []uuid.UUID{id(20)}, dst[i])
		} else {
			require.Empty(t, dst[i])
		}
	}
}

// Compare public results against an independent scan. The pinned dump
// has one distinct non-customer constraint per modifier.
func TestStoreRadiusDump(t *testing.T) {
	if os.Getenv("RULEIX_PRODUCTION_DUMP") == "" {
		t.Skip("set RULEIX_PRODUCTION_DUMP to verify the store-radius workload")
	}
	rows, ids := loadProductionDumpBenchmarkTB(t)
	f := makeStoreRadiusFixture(rows, ids)
	counts := make(map[uuid.UUID]map[uuid.UUID]bool)
	for _, row := range rows {
		if counts[row.StoreUUID] == nil {
			counts[row.StoreUUID] = make(map[uuid.UUID]bool)
		}
		counts[row.StoreUUID][row.CustomerUUID] = true
	}
	var minRadius, maxRadius float64 = math.Inf(1), 0
	for id, circle := range f.stores {
		hits := 0
		for _, p := range f.buyers {
			if storeDistance(p, circle.center) <= circle.meters {
				hits++
			}
		}
		require.Equal(t, len(counts[id]), hits)
		minRadius = min(minRadius, circle.meters)
		maxRadius = max(maxRadius, circle.meters)
	}
	t.Logf("%d rows, %d constraints, %d buyers, %d stores, synthetic radii %.0f to %.0f m",
		len(rows), len(f.rows), len(f.buyers), len(f.stores), minRadius, maxRadius)
	ix, err := ruleix.New[storeRadiusRow, uuid.UUID](storeRadiusSchema()).Build(ruleix.Zip(f.rows, f.ids))
	require.NoError(t, err)
	for _, request := range productionBatchRequests(t, rows, ids, "mixed") {
		q := make([]storeRadiusRow, len(request))
		f.project(q, request)
		dst := make([][]uuid.UUID, len(q))
		anyMatch := ix.Search(q, dst)
		total := 0
		for i, v := range q {
			want := f.scan(v)
			require.Equal(t, want, dst[i])
			total += len(want)
		}
		require.Equal(t, total > 0, anyMatch)
	}
}

func (f *storeRadiusFixture) scan(q storeRadiusRow) []uuid.UUID {
	var result []uuid.UUID
	for i, row := range f.rows {
		if row.productionDumpOffer != q.productionDumpOffer ||
			row.Activity.since.After(q.Activity.since) || row.Activity.until.Before(q.Activity.until) ||
			row.SlotTime.since.After(q.SlotTime.since) || row.SlotTime.until.Before(q.SlotTime.until) {
			continue
		}
		if storeDistance(q.Point, row.Point) <= row.Meters {
			result = append(result, f.ids[i])
		}
	}
	return result
}
