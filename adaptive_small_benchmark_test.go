package ruleix_test

import (
	"cmp"
	"fmt"
	"slices"
	"testing"

	"github.com/typomaker/ruleix"
)

func adaptiveSmallSchema() ruleix.Rule[[4]int] {
	return ruleix.All(ruleix.Include(func(v [4]int) (int, bool) { return v[0], true }),
		ruleix.Include(func(v [4]int) (int, bool) { return v[1], true }),
		ruleix.Between(func(v [4]int) (int, bool) { return v[2], true },
			func(v [4]int) (int, bool) { return v[3], true }, cmp.Compare[int]))
}

// A 32-byte condition separates routing costs from large-condition copying.
// M1 Max, Go 1.27.3, P1/GOGC100, six 100000-call pairs versus 3238854:
// union-two repeat -10.74%; the eight-survivor boundary control -0.62%,
// unresolved. Both allocate zero. See docs/adaptive-between.md.
//
//nolint:gocognit // Keep the condition-size control and query-diversity matrix in one benchmark.
// Latest row checkpoint, same M1/Go/P1/GOGC100, six 100000-call pairs:
// two-ID boundary control -1.13%; see docs/adaptive-between.md for full controls.
func BenchmarkAdaptiveSmall(b *testing.B) {
	for _, survivors := range []int{2, 4, 8} {
		for _, mode := range []string{"repeat", "varied", "boundary-equal"} {
			b.Run(fmt.Sprintf("Remain%d/%s", survivors, mode), func(b *testing.B) {
				rows := make([][4]int, 1024)
				ids := make([]int, len(rows))
				for i := range rows {
					rows[i] = [4]int{i / 16, (i % 16) / survivors, 4 * (i % 32), 1000 + 4*(i%32)}
					ids[i] = i
				}
				index, err := ruleix.New[[4]int, int](adaptiveSmallSchema()).Build(ruleix.Zip(rows, ids))
				if err != nil {
					b.Fatal(err)
				}
				var bank [16][][4]int
				for k := range bank {
					bank[k] = make([][4]int, 100)
					for j := range bank[k] {
						q := [4]int{k, 0, 128, 1000}
						if mode == "varied" {
							q[2], q[3] = (k*100+j)%128, 1000+j%128
						}
						if mode == "boundary-equal" {
							q[2], q[3] = 64+j%3, 1001+j%3
						}
						bank[k][j] = q
					}
				}
				out := make([][]int, 100)
				for j := range out {
					out[j] = make([]int, 0, 16)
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

func TestOrderedAllCaptureScalarAdaptiveSmall(t *testing.T) {
	rows := make([][4]int, 1024)
	ids := make([]int, len(rows))
	for i := range rows {
		rows[i] = [4]int{i / 16, (i % 16) / 8, 4 * (i % 32), 1000 + 4*(i%32)}
		ids[i] = i
	}
	index, err := ruleix.New[[4]int, int](adaptiveSmallSchema()).Build(ruleix.Zip(rows, ids))
	if err != nil {
		t.Fatal(err)
	}
	query := make([][4]int, 100)
	out := make([][]int, len(query))
	for i := range query {
		query[i] = [4]int{i % 16, 0, 64 + i%3, 1001 + i%3}
	}
	index.Search(query, out)
	for i, q := range query {
		var want []int
		for j, row := range rows {
			if row[0] == q[0] && row[1] == q[1] && row[2] <= q[2] && q[3] <= row[3] {
				want = append(want, ids[j])
			}
		}
		if !slices.Equal(want, out[i]) {
			t.Fatalf("small condition row %d differs from scalar", i)
		}
	}
}
