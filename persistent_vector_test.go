package ruleix

import (
	"math"
	"math/rand/v2"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPersistentVectorSparseBoundariesAndOldViews(t *testing.T) {
	var empty persistentVector[int]
	require.Zero(t, empty.Len())
	require.Panics(t, func() { empty.Get(0) })
	positions := []uint32{0, 255, 256, 16383, 16384, 1048575, 1048576, math.MaxUint32}
	editor := empty.Edit()
	for n, position := range positions {
		editor.Set(position, n+1)
	}
	first := editor.Freeze()
	require.Equal(t, uint64(1)<<32, first.Len())
	for n, position := range positions {
		require.Equal(t, n+1, first.Get(position))
	}
	require.Zero(t, first.Get(512))
	require.Zero(t, first.Get(1<<30))
	require.Zero(t, empty.Len())
	require.Nil(t, empty.root)
	require.Panics(t, func() { editor.Set(0, 7) })
	require.Panics(t, func() { editor.Truncate(0) })
	require.Panics(t, func() { editor.Freeze() })
	second := first.Edit()
	second.Set(0, -1)
	changed := second.Freeze()
	require.Equal(t, 1, first.Get(0))
	require.Equal(t, -1, changed.Get(0))
	require.Same(t, first.page(math.MaxUint32>>vectorPageBits), changed.page(math.MaxUint32>>vectorPageBits))
}

func TestPersistentVectorSharesUntouchedPagesAndPaths(t *testing.T) {
	editor := (persistentVector[int]{}).Edit()
	for _, position := range []uint32{0, vectorPageSize, vectorPageSize * vectorBranchSize} {
		editor.Set(position, 12)
	}
	first := editor.Freeze()
	changed := first.Edit()
	changed.Set(1, 21)
	root, page := changed.view.root, changed.view.page(0)
	changed.Set(2, 22)
	require.Same(t, root, changed.view.root, "one batch edits a directory path once")
	require.Same(t, page, changed.view.page(0))
	second := changed.Freeze()
	require.NotSame(t, first.root, second.root)
	require.NotSame(t, first.page(0), second.page(0))
	require.NotSame(t, first.page(1), second.page(1), "copied directory owns its inline headers")
	require.Same(t, &first.page(1).items[0], &second.page(1).items[0], "untouched data stays shared")
	require.Same(t, first.root.children[1], second.root.children[1])
	require.Zero(t, first.Get(1))
	require.Equal(t, 21, second.Get(1))
}

func TestPersistentVectorTruncateAndRegrow(t *testing.T) {
	editor := (persistentVector[*int]{}).Edit()
	values := make([]int, vectorPageSize*2+1)
	for n := range values {
		values[n] = n
		editor.Set(uint32(n), &values[n])
	}
	original := editor.Freeze()
	short := original.Edit()
	require.Panics(t, func() { short.Truncate(original.Len() + 1) })
	short.Truncate(original.Len())
	short.Truncate(7)
	page := short.view.page(0)
	for _, pointer := range page.items[len(page.items):cap(page.items)] {
		require.Nil(t, pointer, "truncation releases tail references in the edited page")
	}
	short.Set(14, &values[14])
	regrown := short.Freeze()
	require.Equal(t, uint64(15), regrown.Len())
	for n := uint32(7); n < 14; n++ {
		require.Nil(t, regrown.Get(n), "regrowth cannot revive truncated slots")
	}
	require.Same(t, &values[14], regrown.Get(14))
	require.Same(t, &values[400], original.Get(400))
	require.Panics(t, func() { regrown.Get(15) })
	zero := regrown.Edit()
	zero.Truncate(0)
	zero.Set(3, &values[3])
	last := zero.Freeze()
	require.Nil(t, last.Get(0))
	require.Same(t, &values[3], last.Get(3))
}

func TestPersistentVectorTruncateAcrossDirectoryLevels(t *testing.T) {
	editor := (persistentVector[int]{}).Edit()
	editor.Set(0, 10)
	editor.Set(16384, 20)
	editor.Set(math.MaxUint32, 30)
	old := editor.Freeze()
	for _, length := range []uint64{16384, 256, 1} {
		edit := old.Edit()
		edit.Truncate(length)
		next := edit.Freeze()
		require.Equal(t, length, next.Len())
		require.Equal(t, 10, next.Get(0))
		require.Zero(t, next.height)
		require.Equal(t, 30, old.Get(math.MaxUint32))
	}
	sparse := (persistentVector[int]{}).Edit()
	sparse.Set(math.MaxUint32, 100)
	sparse.Truncate(1)
	require.Nil(t, sparse.view.root)
	require.Zero(t, sparse.view.height)
	sparse.Set(0, 2)
	require.Zero(t, sparse.view.height)
	require.Equal(t, 2, sparse.Freeze().Get(0))
}

func TestPersistentVectorMatchesIndependentSlice(t *testing.T) {
	rng := rand.New(rand.NewPCG(17, 29))
	var view persistentVector[int]
	var model []int
	for step := range 2000 {
		previous := view
		before := append([]int(nil), model...)
		edit := view.Edit()
		if len(model) != 0 && step%5 == 0 {
			length := rng.IntN(len(model) + 1)
			edit.Truncate(uint64(length))
			model = model[:length]
		} else {
			position := rng.IntN(20000)
			if position >= len(model) {
				model = append(model, make([]int, position+1-len(model))...)
			}
			model[position] = step + 1
			edit.Set(uint32(position), step+1)
		}
		view = edit.Freeze()
		require.Equal(t, uint64(len(model)), view.Len())
		for range 8 {
			if len(model) != 0 {
				position := rng.IntN(len(model))
				require.Equal(t, model[position], view.Get(uint32(position)))
			}
			if len(before) != 0 {
				position := rng.IntN(len(before))
				require.Equal(t, before[position], previous.Get(uint32(position)))
			}
		}
	}
}

func TestPersistentVectorConcurrentPinnedAndPublishedReaders(t *testing.T) {
	const other = vectorPageSize*vectorBranchSize + 1
	editor := (persistentVector[uint64]{}).Edit()
	editor.Set(0, 10)
	editor.Set(other, 11)
	pinned := editor.Freeze()
	var published atomic.Pointer[persistentVector[uint64]]
	published.Store(&pinned)
	var readers sync.WaitGroup
	var invalid atomic.Bool
	stop := make(chan struct{})
	for range 4 {
		readers.Add(1)
		go func() {
			defer readers.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				view := published.Load()
				if view.Get(other) != view.Get(0)+1 || pinned.Get(0) != 10 || pinned.Get(other) != 11 {
					invalid.Store(true)
				}
			}
		}()
	}
	for value := uint64(20); value < 1000; value++ {
		edit := published.Load().Edit()
		edit.Set(0, value)
		edit.Set(other, value+1)
		next := edit.Freeze()
		published.Store(&next)
	}
	close(stop)
	readers.Wait()
	require.False(t, invalid.Load())
}
