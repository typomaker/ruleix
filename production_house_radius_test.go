package ruleix_test

import (
	"bytes"
	"cmp"
	"math"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/typomaker/ruleix"
)

// Each modifier may have many house circles. Neither
// the stored rule nor the query carries a buyer ID into the index.
type houseRadiusRow struct {
	productionDumpOffer
	Activity, SlotTime productionDumpRange
	Point              ruleix.GeoPoint
	Meters             float64
}

const houseMeters = 30

type houseRadiusFixture struct {
	rows      []houseRadiusRow
	ids       []uuid.UUID
	buyers    map[uuid.UUID]ruleix.GeoPoint
	home      map[uuid.UUID]int
	centers   []ruleix.GeoPoint
	occupancy []int
}

// Independent great-circle distance for scan checks.
func houseDistance(a, b ruleix.GeoPoint) float64 {
	const rad = math.Pi / 180
	x, y := math.Sin((a.Lat-b.Lat)*rad/2), math.Sin((a.Lon-b.Lon)*rad/2)
	h := x*x + math.Cos(a.Lat*rad)*math.Cos(b.Lat*rad)*y*y
	return 2 * 6371008.8 * math.Asin(math.Sqrt(min(1, h)))
}

type houseCondition struct {
	id             uuid.UUID
	offer          productionDumpOffer
	activity, slot productionDumpRange
}

func conditionForHouse(r productionDumpConstraint, id uuid.UUID) houseCondition {
	return houseCondition{id, r.productionDumpOffer, r.Activity, r.SlotTime}
}

// Assign stable ordinals to complete non-buyer tuples in input order.
// A home may split a class at the occupancy cap but never join two classes.
func houseGroups(rows []productionDumpConstraint, ids []uuid.UUID, limit int) [][]uuid.UUID {
	ordinals := make(map[houseCondition]int)
	profiles := make(map[uuid.UUID][]int)
	for i, r := range rows {
		k := conditionForHouse(r, ids[i])
		if ordinals[k] == 0 {
			ordinals[k] = len(ordinals) + 1
		}
		profiles[r.CustomerUUID] = append(profiles[r.CustomerUUID], ordinals[k])
	}
	buyers := make([]uuid.UUID, 0, len(profiles))
	for buyer, list := range profiles {
		slices.Sort(list)
		profiles[buyer] = slices.Compact(list)
		buyers = append(buyers, buyer)
	}
	slices.SortFunc(buyers, func(a, b uuid.UUID) int {
		return cmp.Or(slices.Compare(profiles[a], profiles[b]), bytes.Compare(a[:], b[:]))
	})
	var groups [][]uuid.UUID
	for len(buyers) > 0 {
		n := 1
		for n < min(len(buyers), limit) && slices.Equal(profiles[buyers[0]], profiles[buyers[n]]) {
			n++
		}
		groups = append(groups, buyers[:n:n])
		buyers = buyers[n:]
	}
	return groups
}

// Four synthetic cities, eight districts per city and 10 x 10 homes per
// district. Separate neighboring centers by over 90 m. Cycle through cities
// and districts so a large modifier can span distant locations.
func houseCenter(i int) ruleix.GeoPoint {
	city, district, block, slot := i%4, i/4%8, i/3200, i/32%100
	return ruleix.GeoPoint{
		Lat: 49 + float64(city)*3 + float64(district)*.035 + float64(slot/10)*.001,
		Lon: 35 + float64(city)*6 + float64(block)*.05 + float64(slot%10)*.002,
	}
}

func makeHouseRadiusFixture(rows []productionDumpConstraint, ids []uuid.UUID, size int) houseRadiusFixture {
	f := houseRadiusFixture{buyers: make(map[uuid.UUID]ruleix.GeoPoint), home: make(map[uuid.UUID]int)}
	rng := rand.New(rand.NewPCG(1234, 7919))
	for h, group := range houseGroups(rows, ids, size) {
		f.centers = append(f.centers, houseCenter(h))
		f.occupancy = append(f.occupancy, len(group))
		for _, buyer := range group {
			p := f.centers[h]
			// Different resident positions, all comfortably inside their own circle.
			p.Lat += (rng.Float64() - .5) * .0002
			p.Lon += (rng.Float64() - .5) * .0003
			f.buyers[buyer], f.home[buyer] = p, h
		}
	}
	f.collapse(rows, ids)
	return f
}

func (f *houseRadiusFixture) collapse(rows []productionDumpConstraint, ids []uuid.UUID) {
	type key struct {
		house     int
		condition houseCondition
	}
	seen := make(map[key]struct{})
	for i, r := range rows {
		h := f.home[r.CustomerUUID]
		k := key{h, conditionForHouse(r, ids[i])}
		if _, exists := seen[k]; exists {
			continue
		}
		seen[k] = struct{}{}

		f.rows = append(f.rows, houseRadiusRow{r.productionDumpOffer, r.Activity, r.SlotTime, f.centers[h], houseMeters})
		f.ids = append(f.ids, ids[i])
	}
}

func (f *houseRadiusFixture) project(dst []houseRadiusRow, src []productionDumpConstraint) {
	for i, row := range src {
		// The absent-customer control maps to (0,0), outside every city.
		dst[i] = houseRadiusRow{row.productionDumpOffer, row.Activity, row.SlotTime, f.buyers[row.CustomerUUID], 0}
	}
}

// Mirror all other production operands, including absent fields.
func houseRadiusBetween(
	get func(houseRadiusRow) productionDumpRange,
) ruleix.Rule[houseRadiusRow] {
	return ruleix.Between(
		func(c houseRadiusRow) (time.Time, bool) { return get(c).since.Truncate(time.Second), true },
		func(c houseRadiusRow) (time.Time, bool) { return get(c).until.Truncate(time.Second), true },
		time.Time.Compare,
	)
}

func houseRadiusAbsent[V any](houseRadiusRow) (V, bool) {
	var zero V
	return zero, false
}

func houseRadiusSchema() ruleix.Rule[houseRadiusRow] {
	return ruleix.All(
		houseRadiusBetween(func(c houseRadiusRow) productionDumpRange { return c.Activity }),
		ruleix.CompareBy(houseRadiusAbsent[int], houseRadiusAbsent[ruleix.Operator], cmp.Compare[int]),
		houseRadiusBetween(func(c houseRadiusRow) productionDumpRange { return c.SlotTime }),
		ruleix.WithinRadiusBy(
			func(c houseRadiusRow) (ruleix.GeoPoint, bool) { return c.Point, true },
			func(c houseRadiusRow) (float64, bool) { return c.Meters, true },
		),
		ruleix.Include(houseRadiusAbsent[uuid.UUID]), // CustomerUUIDNot
		ruleix.Include(houseRadiusAbsent[string]),    // CustomerSegment
		ruleix.Include(houseRadiusAbsent[string]),    // CustomerSegmentNot
		ruleix.Include(houseRadiusAbsent[bool]),      // CustomerFraud
		ruleix.Include(func(c houseRadiusRow) (uuid.UUID, bool) { return c.StoreUUID, true }),
		ruleix.Include(houseRadiusAbsent[uuid.UUID]), // StoreUUIDNot
		ruleix.Include(houseRadiusAbsent[int]),       // DeliveryAreaID
		ruleix.Include(houseRadiusAbsent[int]),       // RegionID
		ruleix.Include(houseRadiusAbsent[int]),       // RegionIDNot
		ruleix.Include(houseRadiusAbsent[uuid.UUID]), // RetailerUUID
		ruleix.Include(houseRadiusAbsent[uuid.UUID]), // RetailerUUIDNot
		ruleix.Include(houseRadiusAbsent[string]),    // Vertical
		ruleix.Include(houseRadiusAbsent[string]),    // VerticalNot
		ruleix.Include(func(c houseRadiusRow) (string, bool) { return c.SlotType, true }),
		ruleix.Include(func(c houseRadiusRow) (string, bool) { return c.SlotDay, true }),
		ruleix.All(
			ruleix.Include(houseRadiusAbsent[string]), // Platform.Name
			ruleix.CompareBy(houseRadiusAbsent[[3]int], houseRadiusAbsent[ruleix.Operator], compareProductionDumpVersion),
		),
		ruleix.Include(houseRadiusAbsent[bool]),      // DBS
		ruleix.Include(houseRadiusAbsent[string]),    // MarketType
		ruleix.Include(houseRadiusAbsent[[2]string]), // ABTest
		ruleix.Include(houseRadiusAbsent[[2]string]), // ABTestNot
	)
}
