package ruleix_test

import (
	"math/rand/v2"
	"os"
	"slices"
	"testing"

	"github.com/google/uuid"
	"github.com/typomaker/ruleix"
)

// M1 Max, Go 1.27.3, GOMAXPROCS=1 GOGC=100, -benchtime=10000x -benchmem.
// Use RULEIX_GEO_HOLDOUT=1 for an independent permutation of the radii.
// Current/BVH/adaptive mean us per batch were 12.31/12.42/12.27 uniform
// and 321.29/126.04/117.12 balanced. See docs/independent-levels.md.
func BenchmarkProductionHouseLevels(b *testing.B) {
	rows, ids := loadProductionDumpBenchmark(b)
	f := makeHouseRadiusFixture(rows, ids, 50)
	seed := uint64(11)
	if os.Getenv("RULEIX_GEO_HOLDOUT") != "" {
		seed = 7919
	}
	stream := newProductionRequestStream(b, productionBatchRequests(b, rows, ids, "mixed"), true)
	bank := make([][]houseRadiusRow, 10000)
	raw := make([]productionDumpConstraint, 100)
	for i := range bank {
		stream.fill(b, raw)
		bank[i] = make([]houseRadiusRow, 100)
		f.project(bank[i], raw)
	}
	for _, profile := range levelProfiles {
		b.Run(profile, func(b *testing.B) {
			data := levelRows(f, profile, seed)
			ref := newLevelReference(b, data, f.ids)
			want := make([][][]uuid.UUID, 64)
			for i := range want {
				want[i] = make([][]uuid.UUID, len(bank[i]))
				ref.search(bank[i], want[i])
			}
			ruleix.LevelBenchForTest(b, houseRadiusSchema(), data, f.ids, bank, want)
		})
	}
}

var levelProfiles = []string{"uniform", "houses", "mixed", "rare", "extreme", "balanced", "center", "global"}

func levelRows(f houseRadiusFixture, profile string, seed uint64) []houseRadiusRow {
	perm := rand.New(rand.NewPCG(seed, 313)).Perm(len(f.centers))
	positions := make(map[ruleix.GeoPoint]int)
	for i, p := range f.centers {
		positions[p] = perm[i]
	}
	data := slices.Clone(f.rows)
	for i, r := range data {
		k := positions[r.Point]
		if profile == "center" {
			k += i % 5
		}
		data[i].Meters = ruleix.LevelRadiusForTest(profile, k)
	}
	return data
}

// Group only by offer and first insertion. No spatial index, Cartesian
// projection, batch reuse or precomputed distances enter the reference.
type levelModifier struct {
	id   uuid.UUID
	rows []houseRadiusRow
}

type levelReference map[productionDumpOffer][]*levelModifier

func newLevelReference(t testing.TB, rows []houseRadiusRow, ids []uuid.UUID) levelReference {
	t.Helper()
	ref := make(levelReference)
	seen := make(map[uuid.UUID]*levelModifier)
	for i, r := range rows {
		m := seen[ids[i]]
		if m == nil {
			m = &levelModifier{id: ids[i]}
			seen[m.id] = m
			ref[r.productionDumpOffer] = append(ref[r.productionDumpOffer], m)
		} else if m.rows[0].productionDumpOffer != r.productionDumpOffer {
			t.Fatal("expected one offer per modifier in the pinned fixture")
		}
		m.rows = append(m.rows, r)
	}
	return ref
}

func (ref levelReference) search(q []houseRadiusRow, dst [][]uuid.UUID) bool {
	found := false
	for i, v := range q {
		dst[i] = dst[i][:0]
		for _, m := range ref[v.productionDumpOffer] {
			for _, r := range m.rows {
				if !r.Activity.since.After(v.Activity.since) && !r.Activity.until.Before(v.Activity.until) &&
					!r.SlotTime.since.After(v.SlotTime.since) && !r.SlotTime.until.Before(v.SlotTime.until) &&
					houseDistance(r.Point, v.Point) <= r.Meters {
					dst[i] = append(dst[i], m.id)
					found = true
					break
				}
			}
		}
	}
	return found
}

func TestHouseLevelFreshParity(t *testing.T) {
	n := 32
	if os.Getenv("RULEIX_HOUSE_FULL") == "1" {
		n = 10000
	}
	b := newHouseMixBank(t, n)
	raw, q := make([]productionDumpConstraint, 100), make([]houseRadiusRow, 100)
	got, want := make([][]uuid.UUID, 100), make([][]uuid.UUID, 100)
	var orders [][]int
	for _, layout := range houseMixes() {
		orders = append(orders, layout.order("shuffle"))
	}
	for _, profile := range levelProfiles {
		data := levelRows(b.fixture, profile, 11)
		ref := newLevelReference(t, data, b.fixture.ids)
		ix, err := ruleix.New[houseRadiusRow, uuid.UUID](houseRadiusSchema()).Build(ruleix.Zip(data, b.fixture.ids))
		if err != nil {
			t.Fatal(err)
		}
		for i := range n {
			b.mix(i, orders[i%len(orders)], raw, q)
			for j := range got {
				got[j] = got[j][:0]
			}
			if ix.Search(q, got) != ref.search(q, want) || !slices.EqualFunc(got, want, slices.Equal[[]uuid.UUID]) {
				t.Fatalf("%s request %d does not match haversine reference", profile, i)
			}
		}
	}
}
