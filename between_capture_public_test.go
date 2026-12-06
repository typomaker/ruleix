package ruleix

import (
	"cmp"
	"fmt"
	"slices"
	"testing"
)

type betweenCaptureValue struct {
	key, lower, upper int
	missing           uint8
	padding           [24]int
}

func betweenCaptureSchema(all bool) Rule[betweenCaptureValue] {
	interval := Between(
		func(v betweenCaptureValue) (int, bool) { return v.lower, v.missing&1 == 0 },
		func(v betweenCaptureValue) (int, bool) { return v.upper, v.missing&2 == 0 }, cmp.Compare[int])
	if all {
		return All(Include(func(v betweenCaptureValue) (int, bool) { return v.key, true }), interval)
	}
	return interval
}
func betweenCaptureRows(n int, aliases bool) ([]betweenCaptureValue, []int) {
	rows := make([]betweenCaptureValue, n)
	ids := make([]int, n)
	for i := range rows {
		rows[i] = betweenCaptureValue{key: i / 2, lower: i * 4, upper: i*4 + 100}
		ids[i] = i
		if aliases {
			ids[i] = i / 2
		}
		if i%29 == 0 {
			rows[i].missing = uint8(i % 4)
		}
	}
	return rows, ids
}

//nolint:gocognit // Exercise the cross-product against an independent scalar oracle.
func TestOrderedAllCaptureScalarBetween(t *testing.T) {
	for _, n := range []int{1, 2, 8, 16, 64, 512, 4096} {
		for _, all := range []bool{false, true} {
			for _, aliases := range []bool{false, true} {
				rows, ids := betweenCaptureRows(n, aliases)
				index, err := New[betweenCaptureValue, int](betweenCaptureSchema(all)).Build(Zip(rows, ids))
				if err != nil {
					t.Fatal(err)
				}
				for _, width := range []int{1, 16, 100} {
					qs := make([]betweenCaptureValue, width)
					want := make([][]int, width)
					out := make([][]int, width)
					for j := range qs {
						q := betweenCaptureValue{key: j % (n/2 + 1), lower: (j%n)*4 + 1, upper: (j%n)*4 + 99, missing: uint8(j % 4)}
						qs[j] = q
						// Between combines each stored side independently for duplicate IDs.
						low, high := map[int]bool{}, map[int]bool{}
						for i, row := range rows {
							if all && row.key != q.key {
								continue
							}
							id := ids[i]
							low[id] = low[id] || row.missing&1 != 0 || (q.missing&1 == 0 && row.lower <= q.lower)
							high[id] = high[id] || row.missing&2 != 0 || (q.missing&2 == 0 && q.upper <= row.upper)
						}
						for id := range low {
							if low[id] && high[id] {
								want[j] = append(want[j], id)
							}
						}
						slices.Sort(want[j])
					}
					for range 2 {
						for j := range out {
							out[j] = out[j][:0]
						}
						index.Search(qs, out)
						for j := range out {
							slices.Sort(out[j])
							if !slices.Equal(out[j], want[j]) {
								t.Fatalf("n=%d all=%v aliases=%v width=%d query=%d got=%v want=%v", n, all, aliases, width, j, out[j], want[j])
							}
						}
					}
				}
			}
		}
	}
}

// Public Search comparison: calibrated paired runs, GOMAXPROCS=1, GOGC=100.
// Candidate 1: N64/Allfalse/repeat/1: 2736.5 -> 2687.5 ns/op, unchanged
// allocation counts; six paired 20000x samples against d9aabc8. See the
// Between optimization report for exact source identities and other controls.
//
//nolint:gocognit // Explicit dimensions keep request composition visible beside the timed loop.
func BenchmarkBetweenCapture(b *testing.B) {
	for _, n := range []int{64, 512} {
		for _, all := range []bool{false, true} {
			for _, mode := range []string{"repeat", "distinct", "empty"} {
				for _, width := range []int{1, 16, 100} {
					b.Run(fmt.Sprintf("N%d/All%v/%s/%d", n, all, mode, width), func(b *testing.B) {
						rows, ids := betweenCaptureRows(n, false)
						index, err := New[betweenCaptureValue, int](betweenCaptureSchema(all)).Build(Zip(rows, ids))
						if err != nil {
							b.Fatal(err)
						}
						var bank [16][]betweenCaptureValue
						for k := range bank {
							bank[k] = make([]betweenCaptureValue, width)
							for j := range bank[k] {
								x := 5
								if mode == "distinct" {
									x = (k*width + j) % n
								}
								if mode == "empty" {
									x = n + 10
								}
								bank[k][j] = betweenCaptureValue{key: x / 2, lower: x*4 + 1, upper: x*4 + 99}
							}
						}
						out := make([][]int, width)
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
}

// BenchmarkBetweenCandidateGroup isolates bounded All validation; the query
// interval is covered by every member of its equality group. Source-only
// controls use a whole-index equality group. Initial six paired 20000x samples
// against 501c024: N512/IDs2/1 -7.6%, IDs8/1 -25.7%, unchanged allocations.
// The audit report records final controls and source identities.
//
//nolint:gocognit // Keep the explicit group-size and batch dimensions beside construction.
func BenchmarkBetweenCandidateGroup(b *testing.B) {
	for _, n := range []int{512, 4096} {
		for _, group := range []int{1, 2, 8, 16, n} {
			for _, width := range []int{1, 100} {
				b.Run(fmt.Sprintf("N%d/IDs%d/%d", n, group, width), func(b *testing.B) {
					rows, ids := betweenCaptureRows(n, false)
					for i := range rows {
						rows[i].key = i / group
					}
					index, err := New[betweenCaptureValue, int](betweenCaptureSchema(true)).Build(Zip(rows, ids))
					if err != nil {
						b.Fatal(err)
					}
					var bank [16][]betweenCaptureValue
					for k := range bank {
						bank[k] = make([]betweenCaptureValue, width)
						for j := range bank[k] {
							key := (k*width + j) % (n / group)
							bank[k][j] = betweenCaptureValue{key: key, lower: (key*group + min(group, 16) - 1) * 4, upper: key*group*4 + 90}
						}
					}
					out := make([][]int, width)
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

// BenchmarkBetweenTiny uses 1,024 IDs and 32 endpoint pairs. Each source group
// has the stated candidate count; raw-distinct and boundary-equal requests
// distinguish endpoint work from class-result reuse. Construction is untimed.
// M1 Max, Go 1.27.3, P1/GOGC100: six paired 100000x samples against
// 16d2cdc: repeated 1/2-ID batches -4.1%/-3.4%; 4/8-ID distinct controls
// -0.06%/-0.47%. Distinct 1/2-ID batches improve 56%/52% in calibrated pairs.
// The audit report records source identities and all production controls.
//
//nolint:gocognit // Keep the candidate, query and batch dimensions explicit.
func BenchmarkBetweenTiny(b *testing.B) {
	for _, count := range []int{1, 2, 4, 8, 16} {
		for _, mode := range []string{"repeat", "distinct", "boundary-equal", "missing"} {
			for _, width := range []int{16, 100} {
				b.Run(fmt.Sprintf("IDs%d/%s/%d", count, mode, width), func(b *testing.B) {
					rows, ids := betweenCaptureRows(1024, false)
					for i := range rows {
						rows[i].key = i / count
						rows[i].lower = (i % 32) * 4
						rows[i].upper = rows[i].lower + 1000
						rows[i].missing = 0
					}
					index, err := New[betweenCaptureValue, int](betweenCaptureSchema(true)).Build(Zip(rows, ids))
					if err != nil {
						b.Fatal(err)
					}
					var bank [16][]betweenCaptureValue
					for k := range bank {
						bank[k] = make([]betweenCaptureValue, width)
						for j := range bank[k] {
							lower, upper := 64, 1000
							if mode == "distinct" {
								lower = (k*width + j) % 128
								upper = 1000 + (k*width+j)%128
							}
							if mode == "boundary-equal" {
								lower = 64 + (j % 3)
								upper = 1001 + (j % 3)
							}
							bank[k][j] = betweenCaptureValue{key: k % (1024 / count), lower: lower, upper: upper}
							if mode == "missing" {
								bank[k][j].missing = uint8(j % 4)
							}
						}
					}
					out := make([][]int, width)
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

//nolint:gocognit // Independent per-ID node sets model duplicates across different equality keys.
func TestOrderedAllCaptureScalarTinyBetween(t *testing.T) {
	for _, count := range []int{1, 2, 4, 8, 16} {
		for _, aliases := range []bool{false, true} {
			rows, ids := betweenCaptureRows(1024, false)
			for i := range rows {
				rows[i].key = i / count
				rows[i].lower = (i % 32) * 4
				rows[i].upper = rows[i].lower + 1000
				rows[i].missing = 0
				if i%37 == 0 {
					rows[i].missing = uint8(i % 4)
				}
				if aliases {
					ids[i] = i / 2
				}
			}
			index, err := New[betweenCaptureValue, int](betweenCaptureSchema(true)).Build(Zip(rows, ids))
			if err != nil {
				t.Fatal(err)
			}
			for _, width := range []int{1, 16, 100} {
				qs := make([]betweenCaptureValue, width)
				want := make([][]int, width)
				out := make([][]int, width)
				for j := range qs {
					q := betweenCaptureValue{key: (j / 25) % (1024 / count),
						lower: 4*(j%32) + j%3, upper: 1000 + 4*(j%32) + j%3, missing: uint8(j % 4)}
					qs[j] = q
					selected, lower, upper := map[int]bool{}, map[int]bool{}, map[int]bool{}
					for i, row := range rows {
						id := ids[i]
						selected[id] = selected[id] || row.key == q.key
						lower[id] = lower[id] || row.missing&1 != 0 || (q.missing&1 == 0 && row.lower <= q.lower)
						upper[id] = upper[id] || row.missing&2 != 0 || (q.missing&2 == 0 && q.upper <= row.upper)
					}
					for id := range selected {
						if selected[id] && lower[id] && upper[id] {
							want[j] = append(want[j], id)
						}
					}
					slices.Sort(want[j])
				}
				for range 2 {
					for j := range out {
						out[j] = out[j][:0]
					}
					index.Search(qs, out)
					for j := range out {
						slices.Sort(out[j])
						if !slices.Equal(out[j], want[j]) {
							t.Fatalf("count=%d aliases=%v width=%d query=%d got=%v want=%v", count, aliases, width, j, out[j], want[j])
						}
					}
				}
			}
		}
	}
}
