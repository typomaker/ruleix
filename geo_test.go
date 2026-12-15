package ruleix

import (
	"fmt"
	"math"
	"math/rand/v2"
	"testing"

	"github.com/stretchr/testify/require"
)

type geoRow struct {
	p                        GeoPoint
	meters                   float64
	missing, noRadius, query bool
	group, banned            int
}

func geoSchema() Rule[geoRow] {
	return WithinRadiusBy(func(v geoRow) (GeoPoint, bool) { return v.p, !v.missing },
		func(v geoRow) (float64, bool) {
			if v.query || v.missing {
				panic("unexpected radius lookup")
			}
			return v.meters, !v.noRadius
		})
}

func TestGeoValidation(t *testing.T) {
	b := New[geoRow, int](geoSchema())
	for _, row := range []geoRow{
		{p: GeoPoint{91, 0}}, {p: GeoPoint{0, -181}}, {p: GeoPoint{math.NaN(), 0}},
		{noRadius: true}, {meters: -1}, {meters: math.NaN()}, {meters: math.Inf(1)},
	} {
		_, err := b.Build(Zip([]geoRow{row}, []int{1}))
		require.Error(t, err)
	}
}

func TestGeoBoundary(t *testing.T) {
	rows := []geoRow{
		{p: GeoPoint{90, 12}}, {p: GeoPoint{0, 180}}, {p: GeoPoint{0, 179.99}, meters: 3000},
		{meters: math.Pi * earthRadiusMeters / 2}, {meters: math.Pi*earthRadiusMeters - 1},
		{meters: math.Pi * earthRadiusMeters}, {missing: true}, {p: GeoPoint{0, 0}},
	}
	ix, err := New[geoRow, int](geoSchema()).Build(Zip(rows, []int{7, 6, 5, 4, 3, 2, 1, 7}))
	require.NoError(t, err)
	for _, tc := range []struct {
		q    geoRow
		want []int
	}{
		{geoRow{p: GeoPoint{90, 45}}, []int{7, 4, 3, 2, 1}},
		{geoRow{p: GeoPoint{0, -180}}, []int{6, 5, 2, 1}},
		{geoRow{p: GeoPoint{0, -179.99}}, []int{5, 3, 2, 1}},
		{geoRow{p: GeoPoint{0, 90}}, []int{4, 3, 2, 1}},
		{geoRow{}, []int{7, 4, 3, 2, 1}},
		{geoRow{missing: true}, []int{1}},
		{geoRow{p: GeoPoint{0, 181}}, []int{1}},
	} {
		tc.q.query = true
		dst := [][]int{{99}}
		require.True(t, ix.Search([]geoRow{tc.q}, dst))
		require.Equal(t, append([]int{99}, tc.want...), dst[0], "%v", tc.q)
	}
}

func geoFixture(n int) ([]geoRow, []int) {
	rng := rand.New(rand.NewPCG(123, 456))
	rows, ids := make([]geoRow, n), make([]int, n)
	for i := range rows {
		rows[i] = geoRow{p: GeoPoint{rng.Float64()*10 - 5, rng.Float64()*10 - 5},
			meters: rng.Float64() * 50000, group: i % 128}
		ids[i] = i
	}
	return rows, ids
}

func geoDistance(a, b GeoPoint) float64 {
	const rad = math.Pi / 180
	x := math.Sin((a.Lat - b.Lat) * rad / 2)
	y := math.Sin((a.Lon - b.Lon) * rad / 2)
	h := x*x + math.Cos(a.Lat*rad)*math.Cos(b.Lat*rad)*y*y
	return 2 * earthRadiusMeters * math.Asin(math.Sqrt(min(1, h)))
}

func TestGeoTree(t *testing.T) {
	rows, ids := geoFixture(1024)
	rows[0].meters = 15000000
	rows[1].missing = true
	rows[2].banned = 42
	ids[1023] = 0
	rows[1023].group = 0
	queries, _ := geoFixture(257)
	queries[2].banned = 42
	queries[256].p = GeoPoint{0, 180}
	for _, mixed := range []bool{false, true} {
		schema := geoSchema()
		if mixed {
			schema = All(Include(func(v geoRow) (int, bool) { return v.group, true }), schema,
				Exclude(func(v geoRow) (int, bool) { return v.banned, v.banned != 0 }))
		}
		ix, err := New[geoRow, int](schema).Build(Zip(rows, ids))
		require.NoError(t, err)
		dst := make([][]int, len(queries))
		require.True(t, ix.Search(queries, dst))
		for i, q := range queries {
			var want []int
			for j, row := range rows[:1023] {
				if mixed && (row.group != q.group || (q.banned != 0 && row.banned == q.banned)) {
					continue
				}
				duplicate := j == 0 && geoDistance(rows[1023].p, q.p) <= rows[1023].meters
				if row.missing || geoDistance(row.p, q.p) <= row.meters || duplicate {
					want = append(want, j)
				}
			}
			require.Equal(t, want, dst[i], "mixed=%v query=%d", mixed, i)
		}
	}
}

func TestGeoInspector(t *testing.T) {
	var inspector Inspector
	rows := []geoRow{{meters: math.Copysign(0, -1)}, {meters: earthRadiusMeters * math.Pi / 180}}
	ix, err := New[geoRow, int](Inspect(&inspector, geoSchema())).Build(Zip(rows, []int{1, 2}))
	require.NoError(t, err)
	require.Equal(t, "geo-radius", inspector.Snapshot().Strategy())
	dst := make([][]int, 2)
	require.True(t, ix.Search([]geoRow{{p: GeoPoint{0, 1}}, {p: GeoPoint{0, 1.000001}}}, dst))
	require.Equal(t, [][]int{{2}, nil}, dst)
}

func TestGeoDirect(t *testing.T) {
	rows, ids := geoFixture(64)
	ids[63] = 0
	rows[61].missing = true
	rows[62].missing = true
	ix, err := New[geoRow, int](geoSchema()).Build(Zip(rows, ids))
	require.NoError(t, err)
	r := ix.root.(*geoRule[geoRow])
	require.True(t, r.matchesID(rows[63], 0))
	require.True(t, r.matchesID(rows[0], 0))
	require.True(t, r.matchesID(rows[0], 61))
	require.False(t, r.matchesID(rows[0], 63))
	require.False(t, r.matchesID(geoRow{missing: true}, 0))
	require.Equal(t, uint64(2), r.cardinality(geoRow{missing: true}, nil))
	require.Equal(t, uint64(2), r.cardinality(geoRow{p: GeoPoint{80, 90}}, nil))
	require.Equal(t, uint64(64), r.cardinality(rows[0], nil))
}

// Apple M1 Max, Go 1.27.3, GOMAXPROCS=1 GOGC=100, -benchtime=300ms -count=3.
// Median ns/op for one repeated point at 1k/10k/100k/1M circles:
// 261.1 / 862.6 / 7156 / 157205. See docs/geo-radius.md for the fixture.
func BenchmarkGeoSearch(b *testing.B) {
	for _, n := range []int{1000, 10000, 100000, 1000000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			rows, ids := geoFixture(n)
			ix, err := New[geoRow, int](geoSchema()).Build(Zip(rows, ids))
			require.NoError(b, err)
			dst := make([][]int, 1)
			b.ReportAllocs()
			for b.Loop() {
				dst[0] = dst[0][:0]
				ix.Search(rows[:1], dst)
			}
		})
	}
}
