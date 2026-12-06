package ruleix

import (
	"slices"
	"sync"
	"testing"
)

//nolint:gocognit // Exercise both representations and batch sizes on shared immutable indexes.
func TestBetweenCapturedConcurrentPublicSearch(t *testing.T) {
	for _, packed := range []bool{false, true} {
		rows, ids := betweenCaptureRows(512, false)
		if packed {
			for i := range rows {
				rows[i].lower = 4 * (i % 32)
				rows[i].upper = rows[i].lower + 100
			}
		}
		index, err := New[betweenCaptureValue, int](betweenCaptureSchema(true)).Build(Zip(rows, ids))
		if err != nil {
			t.Fatal(err)
		}
		var workers sync.WaitGroup
		failures := make(chan bool, 8)
		for range 8 {
			workers.Add(1)
			go func() {
				defer workers.Done()
				valid := true
				for _, width := range []int{1, 16, 100} {
					qs := make([]betweenCaptureValue, width)
					out := make([][]int, width)
					for j := range qs {
						qs[j] = betweenCaptureValue{key: 0, lower: 4, upper: 90}
					}
					for range 20 {
						for j := range out {
							out[j] = out[j][:0]
						}
						index.Search(qs, out)
						for _, found := range out {
							slices.Sort(found)
							valid = valid && slices.Equal(found, []int{0, 1})
						}
					}
				}
				failures <- valid
			}()
		}
		workers.Wait()
		close(failures)
		for valid := range failures {
			if !valid {
				t.Fatal("concurrent Between search differs from scalar result")
			}
		}
	}
}
