package ruleix

import (
	"cmp"
	"fmt"
	"slices"
	"testing"
	"unsafe"
)

// Setup uses posting identity only to select adversarial keys. Both revisions
// receive this identical fixture; timed code calls public Index.Search only.
func redundantCollisionFixture(t testing.TB, width int, shape, mode string) (*Index[[4]int, int], [][4]int) {
	t.Helper()
	schema := All(Include(func(v [4]int) (int, bool) { return v[0], true }),
		Include(func(v [4]int) (int, bool) { return v[1], true }),
		Between(func(v [4]int) (int, bool) { return v[2], true },
			func(v [4]int) (int, bool) { return v[3], true }, cmp.Compare[int]))
	// Keep 32768 distinct two-ID postings over 384 IDs, within native bounds.
	// Seed IDs in insertion order, then assign each anchor one unique ID pair.
	data := make([][4]int, 0, 65920)
	ids := make([]int, 0, cap(data))
	add := func(anchor, id int) {
		data = append(data, [4]int{anchor, 0, id % 16, 1000 + id%16})
		ids = append(ids, id)
	}
	for id := range 384 {
		add(-1, id)
	}
	for anchor := range 32768 {
		add(anchor, anchor%256)
		add(anchor, 256+anchor/256)
	}
	index, err := New[[4]int, int](schema).Build(Zip(data, ids))
	if err != nil {
		t.Fatal(err)
	}
	root := index.root.(*allRule[[4]int])
	if !root.narrowMaskPrepared {
		t.Fatal("fixture did not prepare native batch masks")
	}
	source := root.children[0].(candidateMaskSource[[4]int])
	var buckets [256][]int
	for i := range 32768 {
		address := uintptr(unsafe.Pointer(source.candidateMaskPosting([4]int{i})))
		bucket := (address>>4 ^ address>>12) & 255
		buckets[bucket] = append(buckets[bucket], i)
	}
	var keys []int
	if shape == "colliding" {
		for _, bucket := range buckets {
			if len(bucket) >= width {
				keys = bucket[:width]
				break
			}
		}
	} else {
		for _, bucket := range buckets {
			if len(bucket) != 0 {
				keys = append(keys, bucket[0])
			}
			if len(keys) == width {
				break
			}
		}
	}
	if len(keys) != width {
		t.Fatalf("cannot select %d %s keys", width, shape)
	}
	query := make([][4]int, width)
	for row, key := range keys {
		query[row] = [4]int{key, 0, 128, 1000}
		if mode == "empty" {
			if row == 0 {
				query[row][2] = -1
			} else {
				query[row][1] = -1
			}
		}
	}
	return index, query
}

// M1 Max, Go 1.27.3, P1/GOGC100; six 100000-call pairs versus c0f3c9db:
// Colliding empty/128: 14802.5 -> 14657.5 ns/op (-0.98%, unresolved).
// All eight hit/miss controls: docs/production-path-experiments.md.
func BenchmarkRedundantGroupingCollision(b *testing.B) {
	for _, width := range []int{64, 128} {
		for _, shape := range []string{"spread", "colliding"} {
			for _, mode := range []string{"hit", "empty"} {
				b.Run(fmt.Sprintf("Width%d/%s/%s", width, shape, mode), func(b *testing.B) {
					index, query := redundantCollisionFixture(b, width, shape, mode)
					found := make([][]int, width)
					for row := range found {
						found[row] = make([]int, 0, 2)
					}
					b.ReportAllocs()
					b.ResetTimer()
					for i := 0; i < b.N; i++ {
						for row := range found {
							found[row] = found[row][:0]
						}
						index.Search(query, found)
					}
				})
			}
		}
	}
}

func TestOrderedAllCaptureScalarRedundantGroupingCollision(t *testing.T) {
	for _, width := range []int{64, 128} {
		for _, shape := range []string{"spread", "colliding"} {
			for _, mode := range []string{"hit", "empty"} {
				index, query := redundantCollisionFixture(t, width, shape, mode)
				found := make([][]int, width)
				for row := range found {
					found[row] = []int{-1}
				}
				if index.Search(query, found) != (mode == "hit") {
					t.Fatal("unexpected match flag")
				}
				for row, value := range query {
					want := []int{-1}
					if mode == "hit" {
						want = append(want, value[0]%256, 256+value[0]/256)
					}
					if !slices.Equal(want, found[row]) {
						t.Fatalf("%d %s %s row%d: got %v, want %v", width, shape, mode, row, found[row], want)
					}
				}
			}
		}
	}
}
