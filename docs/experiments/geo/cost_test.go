package geo_test

import (
	"cmp"
	"fmt"
	"math/rand/v2"
	"testing"

	r "github.com/typomaker/ruleix"
)

type row struct {
	p                r.GeoPoint
	radius           float64
	zone, gate, rank int
}

func point(i int) r.GeoPoint {
	return r.GeoPoint{Lat: 48 + float64(i/320)*.03, Lon: 10 + float64(i%320)*.03}
}

// BenchmarkCost uses a fixed PCG stream, 102,400 shuffled IDs and preallocated
// outputs. Apple M1 Max, Go 1.27.3, GOMAXPROCS=1 GOGC=100, 3 x 180ms.
// GateEqGeo/K32/W100 medians at 9a541756 and final were 1,547,827 and
// 146,749 ns/op, 201,122 and 0 B/op, 2,890 and 0 allocs/op.
// See docs/geo-radius.md for the staged measurements and exact variants.
func BenchmarkCost(b *testing.B) {
	for _, compound := range []bool{false, true} {
		for _, k := range []int{1, 8, 16, 32, 64, 65, 256} {
			rows, ids, queries := fixture(k, compound)
			runVariants(b, k, compound, rows, ids, queries)
		}
	}
}

func fixture(k int, compound bool) ([]row, []int, []row) {
	const n = 102400
	size := k
	if compound {
		size = 256
		if k == 65 {
			size = 260
		}
	}
	rng := rand.New(rand.NewPCG(11, 42))
	rows := make([]row, n)
	ids := make([]int, n)
	perm := rng.Perm(n)
	for i, j := range perm {
		p := point(j / size)
		p.Lat += (rng.Float64() - .5) * .002
		p.Lon += (rng.Float64() - .5) * .002
		rows[i] = row{p, 300 + 500*rng.Float64(), j / size, j / k, j / size}
		ids[i] = i
	}
	queries := make([]row, 10000)
	for i := range queries {
		j := rng.IntN(n / k * k)
		p := point(j / size)
		p.Lat += (rng.Float64() - .5) * .001
		p.Lon += (rng.Float64() - .5) * .001
		queries[i] = row{p, 0, j / size, j / k, j / size}
	}
	return rows, ids, queries
}

func runVariants(b *testing.B, k int, compound bool, rows []row, ids []int, queries []row) {
	zone := r.Include(func(x row) (int, bool) { return x.zone, true })
	gate := r.Include(func(x row) (int, bool) { return x.gate, true })
	geo := r.WithinRadiusBy(func(x row) (r.GeoPoint, bool) { return x.p, true },
		func(x row) (float64, bool) { return x.radius, true })
	gte := r.CompareBy(func(x row) (int, bool) { return x.rank, true },
		func(row) (r.Operator, bool) { return r.OperatorGTE, true }, cmp.Compare[int])
	eq := r.CompareBy(func(x row) (int, bool) { return x.rank, true },
		func(row) (r.Operator, bool) { return r.OperatorEQ, true }, cmp.Compare[int])
	type variant struct {
		name string
		rule r.Rule[row]
	}
	variants := []variant{{"Include", zone}, {"ByEQ", eq}, {"GTE", gte}, {"Geo", geo}}
	if compound {
		variants = []variant{
			{"Gate", gate},
			{"GateEq", r.All(gate, zone)},
			{"GateGeo", r.All(gate, geo)},
			{"GateEqGeo", r.All(gate, zone, geo)},
			{"GateGTE", r.All(gate, gte)},
			{"GateEqGTE", r.All(gate, zone, gte)},
			{"GateEqGTEGeo", r.All(gate, zone, gte, geo)},
		}
	}
	for _, v := range variants {
		b.Run(fmt.Sprintf("%s/K%d", v.name, k), func(b *testing.B) {
			ix, err := r.New[row, int](v.rule).Build(r.Zip(rows, ids))
			if err != nil {
				b.Fatal(err)
			}
			qs := queries
			if v.name == "GTE" {
				qs = append([]row(nil), queries...)
				for i := range qs {
					qs[i].rank = 0
				}
			}
			for _, w := range []int{1, 100} {
				b.Run(fmt.Sprintf("W%d", w), func(b *testing.B) {
					measure(b, ix, qs, w, k)
				})
			}
		})
	}
}

func measure(b *testing.B, ix *r.Index[row, int], qs []row, w, k int) {
	dst := make([][]int, w)
	for i := range dst {
		dst[i] = make([]int, 0, k)
	}
	for j := 0; j < 1000; j += w {
		ix.Search(qs[j:j+w], dst)
		for i := range dst {
			if len(dst[i]) != k {
				b.Fatalf("%d expected %d got %d", j, k, len(dst[i]))
			}
			dst[i] = dst[i][:0]
		}
	}
	b.ReportAllocs()
	j := 0
	for b.Loop() {
		for i := range dst {
			dst[i] = dst[i][:0]
		}
		ix.Search(qs[j:j+w], dst)
		j += w
		if j == len(qs) {
			j = 0
		}
	}
}
