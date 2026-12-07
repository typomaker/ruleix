package ruleix

import (
	"fmt"
	"slices"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRedundantGroupingConcurrentPublicSearch(t *testing.T) {
	schema := All(Include(func(v [2]int) (int, bool) { return v[0], true }),
		Include(func(v [2]int) (int, bool) { return v[1], true }))
	data := make([][2]int, 256)
	external := make([]int, len(data))
	for i := range data {
		data[i], external[i] = [2]int{i / 2, 0}, i
	}
	index, err := New[[2]int, int](schema).Build(Zip(data, external))
	require.NoError(t, err)
	require.True(t, index.root.(*allRule[[2]int]).narrowMaskPrepared)
	var wait sync.WaitGroup
	failures := make(chan error, 8)
	for worker := range 8 {
		wait.Add(1)
		go func() {
			defer wait.Done()
			failures <- checkConcurrentPostingGroups(index, worker)
		}()
	}
	wait.Wait()
	close(failures)
	for err := range failures {
		require.NoError(t, err)
	}
}

// Alternate chunk widths and all-empty batches on one immutable index. This
// exercises recycled scratch across ordinary marks and arranged row groups.
func checkConcurrentPostingGroups(index *Index[[2]int, int], worker int) error {
	for round, width := range []int{128, 5, 100, 16, 128, 5, 100, 128} {
		values := make([][2]int, width)
		found := make([][]int, width)
		wantMatched := false
		for row := range values {
			key := (row + worker + round) % 128
			if row%17 == 0 || round == 4 {
				key = -1
			}
			values[row], found[row] = [2]int{key, 0}, []int{-99}
			wantMatched = wantMatched || key >= 0
		}
		if index.Search(values, found) != wantMatched {
			return fmt.Errorf("worker %d round %d: unexpected match flag", worker, round)
		}
		for row, query := range values {
			want := []int{-99}
			if query[0] >= 0 {
				want = append(want, 2*query[0], 2*query[0]+1)
			}
			if !slices.Equal(want, found[row]) {
				return fmt.Errorf("worker %d round %d row %d: got %v, want %v", worker, round, row, found[row], want)
			}
		}
	}
	return nil
}
