package ruleix

import (
	"hash/maphash"
	"math"
	"math/rand/v2"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPersistentOffsetsGrowthReplacementAndOldViews(t *testing.T) {
	var empty persistentOffsets[int]
	_, found := empty.Get(0)
	require.False(t, found)
	edit := empty.Edit()
	for n := range 5000 {
		edit.Set(n, uint32(n*3))
	}
	first := edit.Freeze()
	require.Equal(t, uint64(5000), first.Len())
	for n := range 5000 {
		value, exists := first.Get(n)
		require.True(t, exists)
		require.Equal(t, uint32(n*3), value)
	}
	require.Panics(t, func() { edit.Set(0, 0) })
	require.Panics(t, func() { edit.Delete(0) })
	require.Panics(t, func() { edit.Reserve(0) })
	require.Panics(t, func() { edit.Freeze() })
	changed := first.Edit()
	changed.Set(100, 999)
	require.True(t, changed.Delete(101))
	require.False(t, changed.Delete(-100))
	second := changed.Freeze()
	actual, exists := second.Get(100)
	require.True(t, exists)
	require.Equal(t, uint32(999), actual)
	_, exists = second.Get(101)
	require.False(t, exists)
	before, exists := first.Get(100)
	require.True(t, exists)
	require.Equal(t, uint32(300), before)
	_, exists = first.Get(101)
	require.True(t, exists)
	require.Zero(t, empty.Len())
	seen := 0
	second.Range(func(int, uint32) bool { seen++; return false })
	require.Equal(t, 1, seen)
}

func TestPersistentOffsetsRealHashCollisionsAndDeletedReuse(t *testing.T) {
	edit := (persistentOffsets[int]{}).Edit()
	edit.Reserve(100)
	keys := make([]int, 0, 100)
	for key := 0; len(keys) < cap(keys); key++ {
		if maphash.Comparable(edit.view.seed, key)&1023 == 0 {
			keys = append(keys, key)
		}
	}
	for n, key := range keys[:60] {
		edit.Set(key, uint32(n))
	}
	first := edit.Freeze()
	for n, key := range keys[:60] {
		value, exists := first.Get(key)
		require.True(t, exists)
		require.Equal(t, uint32(n), value)
	}
	changed := first.Edit()
	for _, key := range keys[:30] {
		require.True(t, changed.Delete(key))
	}
	deleted := changed.view.deleted
	for n, key := range keys[60:] {
		changed.Set(key, uint32(n+500))
	}
	require.Less(t, changed.view.deleted, deleted)
	second := changed.Freeze()
	for _, key := range keys[:30] {
		_, exists := second.Get(key)
		require.False(t, exists)
		_, exists = first.Get(key)
		require.True(t, exists)
	}
	for n, key := range keys[60:] {
		value, exists := second.Get(key)
		require.True(t, exists)
		require.Equal(t, uint32(n+500), value)
	}
}

func TestPersistentOffsetsMatchesIndependentMap(t *testing.T) {
	rng := rand.New(rand.NewPCG(123, 456))
	var view persistentOffsets[int]
	model := make(map[int]uint32)
	for step := range 3000 {
		previous := view
		key := rng.IntN(400)
		old, existed := model[key]
		edit := view.Edit()
		if step%4 == 0 {
			require.Equal(t, existed, edit.Delete(key))
			delete(model, key)
		} else {
			edit.Set(key, uint32(step))
			model[key] = uint32(step)
		}
		view = edit.Freeze()
		require.Equal(t, uint64(len(model)), view.Len())
		before, found := previous.Get(key)
		require.Equal(t, existed, found)
		require.Equal(t, old, before)
		for range 8 {
			query := rng.IntN(400)
			expected, exists := model[query]
			actual, found := view.Get(query)
			require.Equal(t, exists, found)
			require.Equal(t, expected, actual)
		}
		if step%100 == 0 {
			seen := make(map[int]uint32)
			view.Range(func(key int, value uint32) bool { seen[key] = value; return true })
			require.Equal(t, model, seen)
		}
	}
}

func TestPersistentOffsetsCapacityCleanupAndComparableSemantics(t *testing.T) {
	edit := (persistentOffsets[string]{}).Edit()
	require.False(t, edit.Delete("missing"))
	require.Panics(t, func() { edit.Reserve(uint64(1)<<32 + 1) })
	for n := range 14 {
		edit.Set(string(rune('a'+n)), uint32(n))
	}
	for n := range 10 {
		require.True(t, edit.Delete(string(rune('a'+n))))
	}
	mask := edit.view.mask
	edit.Set("new", 7)
	require.Equal(t, mask, edit.view.mask, "tombstone cleanup need not grow a mostly empty table")
	for n := 10; n < 14; n++ {
		require.True(t, edit.Delete(string(rune('a'+n))))
	}
	require.True(t, edit.Delete("new"))
	cleared := edit.Freeze()
	require.Zero(t, cleared.Len())
	require.Nil(t, cleared.groups.root)
	cleared.Range(func(string, uint32) bool { t.Fatal("empty map visited a key"); return false })
	nans := (persistentOffsets[float64]{}).Edit()
	nans.Set(math.NaN(), 1)
	nans.Set(math.NaN(), 2)
	nans.Set(math.Copysign(0, -1), 3)
	nans.Set(0, 4)
	floats := nans.Freeze()
	require.Equal(t, uint64(3), floats.Len())
	_, found := floats.Get(math.NaN())
	require.False(t, found)
	value, found := floats.Get(math.Copysign(0, -1))
	require.True(t, found)
	require.Equal(t, uint32(4), value)
}

func TestOffsetControlBorrowCandidatesAreVerified(t *testing.T) {
	group := offsetGroup[int]{}
	group.setControl(0, 1)
	group.setControl(1, 0)
	group.setControl(2, offsetDeleted)
	position, found := group.firstControl(0)
	require.True(t, found)
	require.Equal(t, uint8(1), position)
	position, found = group.firstControl(offsetDeleted)
	require.True(t, found)
	require.Equal(t, uint8(2), position)
	_, found = group.firstControl(12)
	require.False(t, found)
	var vector persistentVector[int]
	require.Panics(t, func() { vector.pointer(0) })
	edit := vector.Edit()
	edit.Set(512, 3)
	view := edit.Freeze()
	require.Nil(t, view.pointer(0))
	require.Nil(t, view.pointer(511))
	require.Equal(t, 3, *view.pointer(512))
}

func TestPersistentOffsetsReclaimsHistoricalCapacity(t *testing.T) {
	edit := (persistentOffsets[int]{}).Edit()
	edit.Reserve(5000)
	for n := range 5000 {
		edit.Set(n, uint32(n))
	}
	original := edit.Freeze()
	changed := original.Edit()
	for n := range 4900 {
		require.True(t, changed.Delete(n))
	}
	next := changed.Freeze()
	require.Equal(t, uint64(100), next.Len())
	require.Equal(t, uint32(15), next.mask)
	require.Greater(t, original.mask, next.mask)
	for n := 4900; n < 5000; n++ {
		value, found := next.Get(n)
		require.True(t, found)
		require.Equal(t, uint32(n), value)
	}
	value, found := original.Get(17)
	require.True(t, found)
	require.Equal(t, uint32(17), value)
}

func TestPersistentOffsetsConcurrentPinnedReaders(t *testing.T) {
	edit := (persistentOffsets[int]{}).Edit()
	edit.Reserve(5000)
	for n := range 5000 {
		edit.Set(n, uint32(n))
	}
	edit.Set(0, 10)
	edit.Set(4999, 11)
	pinned := edit.Freeze()
	var published atomic.Pointer[persistentOffsets[int]]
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
				a, first := view.Get(0)
				b, second := view.Get(4999)
				old, exists := pinned.Get(0)
				if !first || !second || b != a+1 || !exists || old != 10 {
					invalid.Store(true)
				}
			}
		}()
	}
	for n := uint32(20); n < 300; n++ {
		changed := published.Load().Edit()
		changed.Set(0, n)
		changed.Set(4999, n+1)
		next := changed.Freeze()
		published.Store(&next)
	}
	close(stop)
	readers.Wait()
	require.False(t, invalid.Load())
}
