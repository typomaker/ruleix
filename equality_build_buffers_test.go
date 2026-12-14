package ruleix

import (
	"fmt"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestEqualityBuildBuffersBoundAndOwnership(t *testing.T) {
	b := &equalityBuildBuffers{released: equalityBufferAdmission - 1}
	for _, capacity := range []int{2, 4, 8, 16, 32} {
		slot := equalityBufferSlot(capacity)
		for range 40 {
			b.release(make([]uint32, capacity))
		}
		require.Equal(t, uint8(32), b.counts[slot])
		first := b.acquire(capacity)
		require.Zero(t, len(first))
		require.Equal(t, capacity, cap(first))
		require.Equal(t, uint8(31), b.counts[slot])
		for range 31 {
			b.acquire(capacity)
		}
		require.Zero(t, b.counts[slot])
		require.Equal(t, capacity, cap(b.acquire(capacity)))
	}
	b.release(make([]uint32, 3))
	require.Equal(t, -1, equalityBufferSlot(3))
	require.Equal(t, 3, cap(b.acquire(3)))
	var absent *equalityBuildBuffers
	absent.release(nil)
	require.Equal(t, []uint32{1, 2, 3}, absent.append([]uint32{1, 2}, 3))
}

func TestEqualityBuildBuffersGrowBeforeRelease(t *testing.T) {
	b := &equalityBuildBuffers{released: equalityBufferAdmission - 1}
	old := []uint32{11, 22}
	grown := b.append(old, 33)
	require.Equal(t, []uint32{11, 22, 33}, grown)
	reused := b.acquire(2)[:2]
	require.Same(t, &old[0], &reused[0])
	reused[0] = 99
	require.Equal(t, uint32(11), grown[0])
	require.Equal(t, []uint32{11, 22, 33, 44}, b.append(grown, 44))
}

func TestEqualityBuildBuffersPostingRepresentations(t *testing.T) {
	for _, pooled := range []bool{false, true} {
		var buffers *equalityBuildBuffers
		if pooled {
			buffers = new(equalityBuildBuffers)
		}
		set := equalitySet{single: 20}
		for _, id := range []uint32{20, 10, 30, 10, 20, 30} {
			set.addWithBuffers(id, buffers)
		}
		require.Equal(t, []uint32{10, 20, 30}, set.smallIDs())
		for id := uint32(0); id < 40; id++ {
			set.addWithBuffers(id, buffers)
		}
		require.Nil(t, set.smallIDs())
		require.Equal(t, uint64(40), set.bits.GetCardinality())
		set.source, set.class = 1, 2
		set.addWithBuffers(40, buffers)
		require.Zero(t, set.source)
		require.Zero(t, set.class)
		require.Equal(t, uint64(41), set.bits.GetCardinality())
	}
	// A duplicate at the exact array limit must not convert or release the array.
	buffers := new(equalityBuildBuffers)
	set := equalitySet{single: 0}
	for id := uint32(1); id < 32; id++ {
		set.addWithBuffers(id, buffers)
	}
	original := &set.smallIDs()[0]
	set.addWithBuffers(3, buffers)
	require.Nil(t, set.bits)
	require.Same(t, original, &set.smallIDs()[0])
	require.Zero(t, buffers.counts[4])
}

func TestEqualityBuildWrapperDisappearsBeforePublication(t *testing.T) {
	schema := Include(func(v int) (int, bool) { return v, v >= 0 })
	ids := &nodeIDAllocator{reuseEqualityBuffers: true}
	first := schema.newState(ids, nil).(*equalityBuildRule[int, int, int])
	second := schema.newState(ids, nil).(*equalityBuildRule[int, int, int])
	require.Same(t, first.buffers, second.buffers)
	first.insert(-1, 4)
	first.insert(8, 0)
	first.insert(8, 1)
	first.insert(9, 2)
	require.True(t, first.wildcard.Contains(4))
	require.Equal(t, []uint32{0, 1}, first.values.get(8).smallIDs())
	require.Same(t, first.eqRule, first.optimize(5))
	// A later builder receives a different workspace; the earlier posting survives.
	other := schema.newState(&nodeIDAllocator{reuseEqualityBuffers: true}, nil).(*equalityBuildRule[int, int, int])
	require.NotSame(t, first.buffers, other.buffers)
	for id := uint32(0); id < 50; id++ {
		other.insert(8, id)
	}
	require.Equal(t, []uint32{0, 1}, first.values.get(8).smallIDs())
}

func TestEqualityBuildBuffersConcurrentOldIndexReaders(t *testing.T) {
	builder := New[int, int](Include(func(v int) (int, bool) { return v, true }))
	rows, ids := make([]int, 8191), make([]int, 8191)
	for i := range rows {
		rows[i], ids[i] = i%1024, i
	}
	old, err := builder.Build(Zip(rows, ids))
	require.NoError(t, err)
	queries := []int{0, 1, 2, 3, 4, 5, 6, 7, 1024}
	want := make([][]int, len(queries))
	old.Search(queries, want)
	ready, stop, done := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	defer func() {
		select {
		case <-stop:
		default:
			close(stop)
		}
	}()
	go func() {
		found := make([][]int, len(queries))
		first := true
		for {
			for i := range found {
				found[i] = found[i][:0]
			}
			old.Search(queries, found)
			if first {
				close(ready)
				first = false
			}
			for i := range found {
				if !slices.Equal(want[i], found[i]) {
					done <- fmt.Errorf("old index changed for query %d", queries[i])
					return
				}
			}
			select {
			case <-stop:
				done <- nil
				return
			default:
			}
		}
	}()
	<-ready
	for _, size := range []int{32768, 16, 128, 65536, 8191} {
		rows, ids = make([]int, size), make([]int, size)
		for i := range rows {
			rows[i], ids[i] = i%1024, 10000+i
		}
		current, buildErr := builder.Build(Zip(rows, ids))
		require.NoError(t, buildErr)
		found := make([][]int, 1)
		current.Search([]int{2}, found)
		expected := 0
		for _, value := range rows {
			if value == 2 {
				expected++
			}
		}
		require.Len(t, found[0], expected)
	}
	close(stop)
	require.NoError(t, <-done)
}

func TestEqualityBuildBuffersLazyAdmission(t *testing.T) {
	b := new(equalityBuildBuffers)
	for range equalityBufferAdmission - 1 {
		b.release(make([]uint32, 2))
	}
	require.Nil(t, b.bins)
	require.Equal(t, 2, cap(b.acquire(2)))
	last := []uint32{11, 22}
	b.release(last)
	require.NotNil(t, b.bins)
	reused := b.acquire(2)[:2]
	require.Same(t, &last[0], &reused[0])
}

func TestEqualityBuildBuffersReuseConvertedPostingWithoutAliasing(t *testing.T) {
	buffers := &equalityBuildBuffers{released: equalityBufferAdmission - 1}
	first := equalitySet{single: 0}
	for id := uint32(1); id < 32; id++ {
		first.addWithBuffers(id, buffers)
	}
	original := &first.smallIDs()[0]
	first.addWithBuffers(32, buffers)
	require.Nil(t, first.smallIDs())
	second := equalitySet{single: 100}
	for id := uint32(101); id < 132; id++ {
		second.addWithBuffers(id, buffers)
	}
	require.Same(t, original, &second.smallIDs()[0])
	for id := uint32(0); id < 33; id++ {
		require.True(t, first.bits.Contains(id))
	}
	for id := uint32(100); id < 132; id++ {
		require.True(t, second.contains(id))
	}
	require.False(t, second.contains(0))
	second.addWithBuffers(110, buffers)
	require.Nil(t, second.bits)
	second.addWithBuffers(132, buffers)
	require.Equal(t, uint64(33), second.bits.GetCardinality())
	require.False(t, second.bits.Contains(0))
}
