package ruleix_test

import (
	"cmp"
	"fmt"
	"slices"
	"testing"

	"github.com/typomaker/ruleix"
)

type adaptiveValue struct {
	buyer, store, day, low, high, nextLow, nextHigh int
	missing                                         uint8
	padding                                         [24]uint64
}

func adaptiveSchema() ruleix.Rule[adaptiveValue] {
	return ruleix.All(
		ruleix.Include(func(v adaptiveValue) (int, bool) { return v.buyer, true }),
		ruleix.Include(func(v adaptiveValue) (int, bool) { return v.store, v.missing&1 == 0 }),
		ruleix.Include(func(v adaptiveValue) (int, bool) { return v.day, v.missing&2 == 0 }),
		ruleix.Between(func(v adaptiveValue) (int, bool) { return v.low, v.missing&4 == 0 },
			func(v adaptiveValue) (int, bool) { return v.high, v.missing&8 == 0 }, cmp.Compare[int]),
		ruleix.Between(func(v adaptiveValue) (int, bool) { return v.nextLow, v.missing&16 == 0 },
			func(v adaptiveValue) (int, bool) { return v.nextHigh, v.missing&32 == 0 }, cmp.Compare[int]))
}

func adaptiveRows(source, survivors int, mode string, aliases, wild bool) ([]adaptiveValue, []int) {
	rows := make([]adaptiveValue, 1024)
	ids := make([]int, len(rows))
	for i := range rows {
		slot := i % source
		rows[i] = adaptiveValue{buyer: i / source, store: slot / survivors, day: 1,
			low: (i % 32) * 4, high: (i%32)*4 + 1000, nextLow: (i % 64) * 2, nextHigh: (i%64)*2 + 1000}
		ids[i] = i
		if aliases {
			ids[i] = i / 2
		}
		if wild && i%17 == 0 {
			rows[i].missing = uint8(i % 64)
		}
		if mode == "day-narrow" {
			rows[i].day = slot % survivors
		}
	}
	return rows, ids
}

func adaptiveRequest(source, survivors, width, turn int, mode string) []adaptiveValue {
	query := make([]adaptiveValue, width)
	for j := range query {
		store := 0
		if mode == "wide-union" || mode == "distinct" {
			store = j % (source / survivors)
		}
		q := adaptiveValue{buyer: turn % (1024 / source), store: store, day: 1,
			low: 128, high: 1000, nextLow: 128, nextHigh: 1000}
		if mode == "tail" {
			q.store = source/survivors - 1
		}
		if mode == "distinct" || mode == "varied" {
			q.low, q.high = (turn*width+j)%128, 1000+(j%128)
		}
		if mode == "boundary-equal" {
			q.low, q.high = 64+j%3, 1001+j%3
		}
		if mode == "range-narrow" {
			q.low = 0
		}
		if mode == "day-narrow" {
			q.day = 0
		}
		if mode == "empty" {
			q.store = -1
		}
		if mode == "range-empty" {
			q.low = -1
		}
		if mode == "missing" {
			q.missing = uint8(j % 64)
		}
		query[j] = q
	}
	return query
}

// Each logical node unions its own stored values for a repeated ID. In
// particular, equality keys and interval endpoints may come from different rows.
func adaptiveScalar(rows []adaptiveValue, ids []int, q adaptiveValue) []int {
	proof := make(map[int]uint8)
	for i, row := range rows {
		var matched uint8
		if row.buyer == q.buyer {
			matched |= 1
		}
		if row.missing&1 != 0 || q.missing&1 == 0 && row.store == q.store {
			matched |= 2
		}
		if row.missing&2 != 0 || q.missing&2 == 0 && row.day == q.day {
			matched |= 4
		}
		if row.missing&4 != 0 || q.missing&4 == 0 && row.low <= q.low {
			matched |= 8
		}
		if row.missing&8 != 0 || q.missing&8 == 0 && q.high <= row.high {
			matched |= 16
		}
		if row.missing&16 != 0 || q.missing&16 == 0 && row.nextLow <= q.nextLow {
			matched |= 32
		}
		if row.missing&32 != 0 || q.missing&32 == 0 && q.nextHigh <= row.nextHigh {
			matched |= 64
		}
		proof[ids[i]] |= matched
	}
	var found []int
	for id, matched := range proof {
		if matched == 127 {
			found = append(found, id)
		}
	}
	slices.Sort(found)
	return found
}

// Latest adaptive row checkpoint: Go 1.27.3/M1 Max/P1/GOGC100 versus fb79e4e;
// six 100000-call mixed samples: -3.99%, p99 -7.65%, zero allocations.
//nolint:gocognit // Cross-product exercises independent node unions and sparse masks.
func TestOrderedAllCaptureScalarAdaptive(t *testing.T) {
	for _, source := range []int{1, 2, 4, 8, 16, 32, 64} {
		for _, survivors := range []int{1, 2, 4, 8, source} {
			if survivors > source {
				continue
			}
			for _, mode := range []string{
				"repeat", "tail", "distinct", "varied", "wide-union", "boundary-equal",
				"range-narrow", "day-narrow", "empty", "range-empty", "missing",
			} {
				for _, aliases := range []bool{false, true} {
					rows, ids := adaptiveRows(source, survivors, mode, aliases, true)
					index, err := ruleix.New[adaptiveValue, int](adaptiveSchema()).Build(ruleix.Zip(rows, ids))
					if err != nil {
						t.Fatal(err)
					}
					width := 16
					if source == 64 && mode == "wide-union" {
						width = 100
					}
					query := adaptiveRequest(source, survivors, width, 0, mode)
					out := make([][]int, len(query))
					for j := range out {
						if j%2 == 0 {
							out[j] = []int{-7}
						}
					}
					matched := index.Search(query, out)
					anyMatch := false
					for j, q := range query {
						want := adaptiveScalar(rows, ids, q)
						anyMatch = anyMatch || len(want) != 0
						if j%2 == 0 {
							want = append([]int{-7}, want...)
						}
						if !slices.Equal(want, out[j]) {
							t.Fatalf("source=%d survivors=%d mode=%s aliases=%v query=%d got=%v want=%v",
								source, survivors, mode, aliases, j, out[j], want)
						}
					}
					if matched != anyMatch {
						t.Fatal("Search bool differs from scalar result")
					}
				}
			}
		}
	}
}

// Public Search only. Construction/generation/output storage are outside timing;
// M1 Max, Go 1.27.3, P1/GOGC100, six 10000-call pairs versus 3238854:
// bounded union-two routing: Fresh mixed -1.48%; six 100000-call confirmation
// gives -0.98%, unresolved. Search stays at zero allocations. Exact controls
// and frozen source identities: docs/adaptive-between.md.
//
//nolint:gocognit // Keep the source, remaining-ID, diversity and width dimensions explicit.
func BenchmarkAdaptiveBatch(b *testing.B) {
	for _, spec := range [][2]int{{32, 2}, {16, 8}, {8, 8}, {32, 32}, {64, 64}, {8, 1}} {
		for _, mode := range []string{
			"repeat", "tail", "distinct", "varied", "wide-union", "boundary-equal",
			"range-narrow", "day-narrow", "empty", "range-empty",
		} {
			for _, width := range []int{16, 100} {
				b.Run(fmt.Sprintf("Source%d/Remain%d/%s/%d", spec[0], spec[1], mode, width), func(b *testing.B) {
					rows, ids := adaptiveRows(spec[0], spec[1], mode, false, false)
					index, err := ruleix.New[adaptiveValue, int](adaptiveSchema()).Build(ruleix.Zip(rows, ids))
					if err != nil {
						b.Fatal(err)
					}
					var bank [16][]adaptiveValue
					for k := range bank {
						bank[k] = adaptiveRequest(spec[0], spec[1], width, k, mode)
					}
					out := make([][]int, width)
					for j := range out {
						out[j] = make([]int, 0, spec[0])
					}
					b.ReportAllocs()
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						for j := range out {
							out[j] = out[j][:0]
						}
						index.Search(bank[i%len(bank)], out)
					}
				})
			}
		}
	}
}
