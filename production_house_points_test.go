package ruleix_test

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/typomaker/ruleix"
)

// A layout assigns buyers to offers without changing the store, slot or
// activity. Buyer zero is the original buyer from the Fresh random walk.
type houseMix struct {
	name   string
	counts []int
}

func houseMixes() []houseMix {
	layouts := []houseMix{{"one", []int{100}}, {"99-1", []int{99, 1}}, {"95-5", []int{95, 5}},
		{"90-10", []int{90, 10}}, {"75-25", []int{75, 25}}, {"50-50", []int{50, 50}}, {"80-15-5", []int{80, 15, 5}}}
	for _, n := range []int{4, 8, 10, 16, 32, 50, 64, 100} {
		counts := make([]int, n)
		for i := range 100 {
			counts[i%n]++
		}
		layouts = append(layouts, houseMix{fmt.Sprintf("u%d", n), counts})
	}
	return layouts
}

func (m houseMix) order(pattern string) []int {
	var slots []int
	for i, n := range m.counts {
		for range n {
			slots = append(slots, i)
		}
	}
	switch pattern {
	case "shuffle":
		rand.New(rand.NewPCG(1234, 7919)).Shuffle(len(slots), func(i, j int) { slots[i], slots[j] = slots[j], slots[i] })
	case "rotate":
		slots = slots[:0]
		for rank := range slices.Max(m.counts) {
			for i, n := range m.counts {
				if rank < n {
					slots = append(slots, i)
				}
			}
		}
	}
	return slots
}

type houseMixBank struct {
	capacity int
	source   []productionDumpConstraint
	buyers   []uuid.UUID
	fixture  houseRadiusFixture
	uuid     *ruleix.Index[productionDumpConstraint, uuid.UUID]
	radius   *ruleix.Index[houseRadiusRow, uuid.UUID]
}

func newHouseMixBank(t testing.TB, n int) *houseMixBank {
	t.Helper()
	if os.Getenv("RULEIX_PRODUCTION_DUMP") == "" {
		t.Skip("set RULEIX_PRODUCTION_DUMP to compare point mixtures")
	}
	rows, ids := loadProductionDumpBenchmarkTB(t)
	f := makeHouseRadiusFixture(rows, ids, 50)
	buyers := make([]uuid.UUID, len(f.centers))
	for id, h := range f.home {
		if buyers[h] == uuid.Nil || bytes.Compare(id[:], buyers[h][:]) < 0 {
			buyers[h] = id
		}
	}
	stream := newProductionRequestStream(t, productionBatchRequests(t, rows, ids, "mixed"), true)
	bank := make([]productionDumpConstraint, n*100)
	for i := range n {
		stream.fill(t, bank[i*100:(i+1)*100])
	}
	base, err := ruleix.New[productionDumpConstraint, uuid.UUID](productionDumpSchema()).Build(ruleix.Zip(rows, ids))
	require.NoError(t, err)
	geo, err := ruleix.New[houseRadiusRow, uuid.UUID](houseRadiusSchema()).Build(ruleix.Zip(f.rows, f.ids))
	require.NoError(t, err)
	unique := make(map[uuid.UUID]struct{})
	for _, id := range ids {
		unique[id] = struct{}{}
	}
	return &houseMixBank{len(unique), bank, buyers, f, base, geo}
}

func (b *houseMixBank) mix(i int, slots []int, raw []productionDumpConstraint, q []houseRadiusRow) {
	copy(raw, b.source[i*100:])
	h := b.fixture.home[raw[0].CustomerUUID]
	for j, k := range slots {
		if k != 0 {
			raw[j].CustomerUUID = b.buyers[(h+k*37)%len(b.buyers)]
		}
	}
	b.fixture.project(q, raw)
}

func TestHousePointMix(t *testing.T) {
	n := 32
	if os.Getenv("RULEIX_HOUSE_FULL") == "1" {
		n = 10000
	}
	b := newHouseMixBank(t, n)
	raw, q := make([]productionDumpConstraint, 100), make([]houseRadiusRow, 100)
	a, z := make([][]uuid.UUID, 100), make([][]uuid.UUID, 100)
	for _, layout := range houseMixes() {
		for _, pattern := range []string{"runs", "rotate", "shuffle"} {
			slots := layout.order(pattern)
			for i := range n {
				b.mix(i, slots, raw, q)
				for j := range a {
					a[j], z[j] = a[j][:0], z[j][:0]
				}
				if b.uuid.Search(raw, a) != b.radius.Search(q, z) || !slices.EqualFunc(a, z, slices.Equal[[]uuid.UUID]) {
					t.Fatalf("parity failure %s %s request %d", layout.name, pattern, i)
				}
			}
		}
	}
}

func TestHouseMixOrder(t *testing.T) {
	for _, layout := range houseMixes() {
		for _, pattern := range []string{"runs", "rotate", "shuffle"} {
			counts := make([]int, len(layout.counts))
			slots := layout.order(pattern)
			require.Len(t, slots, 100)
			for _, k := range slots {
				counts[k]++
			}
			require.Equal(t, layout.counts, counts)
		}
	}
}

// M1 Max, Go 1.27.3, GOMAXPROCS=1 GOGC=100, -benchtime=10000x.
// Shuffled radius requests with 1/4/16/100 points averaged 12.67/14.64/16.84/39.44 us.
// See docs/shared-geo-search.md for paired repeats. Generation is outside the timer.
func BenchmarkProductionHousePoints(b *testing.B) {
	n := 10000
	bank := newHouseMixBank(b, n)
	for _, m := range houseMixes() {
		for _, pattern := range []string{"runs", "rotate", "shuffle"} {
			order := m.order(pattern)
			b.Run(m.name+"/"+pattern+"/Radius", func(b *testing.B) { measureMix(b, bank, order, bank.radius, false) })
			b.Run(m.name+"/"+pattern+"/UUID", func(b *testing.B) { measureMix(b, bank, order, bank.uuid, true) })
		}
	}
}

func measureMix[T any](b *testing.B, bank *houseMixBank, slots []int, ix *ruleix.Index[T, uuid.UUID], byID bool) {
	const chunk = 128
	raw, q := make([]productionDumpConstraint, 100*chunk), make([]houseRadiusRow, 100*chunk)
	values := any(q)
	if byID {
		values = raw
	}
	batch := values.([]T)
	dst := make([][]uuid.UUID, 100)
	for j := range dst {
		dst[j] = make([]uuid.UUID, 0, bank.capacity)
	}
	samples := make([]time.Duration, b.N)
	bank.mix(0, slots, raw[:100], q[:100])
	ix.Search(batch[:100], dst)
	runtime.GC()
	b.ReportAllocs()
	b.ResetTimer()
	b.StopTimer()
	for i := 0; i < b.N; i += chunk {
		n := min(chunk, b.N-i)
		for j := range n {
			bank.mix((i+j)%(len(bank.source)/100), slots, raw[j*100:][:100], q[j*100:][:100])
		}
		b.StartTimer()
		for j := range n {
			for k := range dst {
				dst[k] = dst[k][:0]
			}
			start := time.Now()
			ix.Search(batch[j*100:][:100], dst)
			samples[i+j] = time.Since(start)
		}
		b.StopTimer()
	}
	slices.Sort(samples)
	for _, p := range []int{500, 950, 990, 999} {
		b.ReportMetric(float64(samples[(len(samples)*p+999)/1000-1]), fmt.Sprintf("p%g-ns", float64(p)/10))
	}
}
