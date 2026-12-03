package ruleix

import (
	"cmp"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSourceOnlyMaintenanceDoesNotWritePublishedOwnershipFlags(t *testing.T) {
	source := snapshotPostingFixture()
	prepareBitmapForSearch(source)
	count, checksum := source.GetCardinality(), source.Checksum()
	index := newOrderedIndex(cmp.Compare[int])
	index.insertPosting(1, source)
	index.insertPosting(2, source)
	index.prepareSearch()
	ix := &Index[int, int]{mutable: true, live: source}
	operations := map[string]func() bool{
		"lossy accounting": func() bool {
			_, _, _, all := orderedIndexLossyAccounting[int](nil, source)
			all.Remove(0)
			return all.GetCardinality() == count-1
		},
		"ordered fitting": func() bool {
			private := index
			merged := rebuildSelectedOrderedBoundary(&private, greaterThan, orderedMergeCandidate{position: 0})
			bits := merged.exact(1)
			bits.Remove(0)
			return bits.GetCardinality() == count-1
		},
		"generation fitting": func() bool {
			old := postingGeneration[int]{1: source, 2: source}
			next, _, ok := rebuildPostingGeneration(old, 1, 24, func(int) int { return 0 })
			next[0].Remove(0)
			return ok && next[0].GetCardinality() == count-1
		},
		"generation insert": func() bool {
			state := newLossyBuildState(quantizationLevels[int]{}, 24)
			state.generation[1] = source
			state.retainedBytes = 24 + bitmapBytes(source)
			return state.insert(1, 900000) && state.generation[1].Contains(900000)
		},
		"canonical clone": func() bool {
			interner := newBitmapInterner()
			interner.cloneNew = true
			bits := source
			interner.intern(&bits)
			bits.Remove(0)
			return bits.GetCardinality() == count-1
		},
		"live universe": func() bool {
			bits := ix.universe()
			bits.Remove(0)
			return bits.GetCardinality() == count-1
		},
	}
	for name, operation := range operations {
		t.Run(name, func(t *testing.T) {
			var invalid atomic.Bool
			var workers sync.WaitGroup
			for range 4 {
				workers.Add(1)
				go func() {
					defer workers.Done()
					for range 20 {
						if !operation() {
							invalid.Store(true)
						}
					}
				}()
			}
			workers.Wait()
			require.False(t, invalid.Load())
			require.Equal(t, count, source.GetCardinality())
			require.Equal(t, checksum, source.Checksum())
			require.True(t, source.Contains(0))
			require.False(t, source.Contains(900000))
		})
	}
}
