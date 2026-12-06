package ruleix_test

import (
	"slices"
	"sync"
	"testing"

	"github.com/typomaker/ruleix"
)

func TestAdaptiveConcurrentPublicSearch(t *testing.T) {
	rows, ids := adaptiveRows(64, 2, "distinct", true, true)
	index, err := ruleix.New[adaptiveValue, int](adaptiveSchema()).Build(ruleix.Zip(rows, ids))
	if err != nil {
		t.Fatal(err)
	}
	var workers sync.WaitGroup
	for worker := range 8 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for _, mode := range []string{"varied", "distinct", "wide-union", "tail", "range-empty", "missing"} {
				query := adaptiveRequest(64, 2, 100, worker, mode)
				expected := make([][]int, len(query))
				for i, q := range query {
					expected[i] = adaptiveScalar(rows, ids, q)
				}
				out := make([][]int, len(query))
				for range 8 {
					for i := range out {
						out[i] = out[i][:0]
					}
					index.Search(query, out)
					for i := range out {
						if !slices.Equal(out[i], expected[i]) {
							t.Errorf("concurrent adaptive search differs: %s row %d", mode, i)
							return
						}
					}
				}
			}
		}()
	}
	workers.Wait()
}
