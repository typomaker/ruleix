package ruleix

import (
	"fmt"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

func TestSingleQuerySkipsUnreusablePlans(t *testing.T) {
	for _, test := range []struct {
		single, native bool
		count          int
		wantPlan       bool
	}{
		{true, true, 1, false},
		{true, true, 8, false},
		{false, true, 1, true},
		{true, false, 1, false},
		{true, true, 16, false},
		{false, true, 16, true},
		{false, false, 16, true},
	} {
		t.Run(fmt.Sprintf("single=%t/native=%t/count=%d", test.single, test.native, test.count), func(t *testing.T) {
			ids := make([]uint32, test.count)
			for i := range ids {
				ids[i] = uint32(i)
			}
			r := &allRule[int]{native: test.native, children: []Rule[int]{&countingRule{ids: ids}, &countingRule{ids: ids}}}
			r.prepareSearch()
			pool := newLocalBitmapPool(0)
			if test.single {
				pool.searchFlags = singleQueryFlag
			}
			var ranked [2]rankedBitmap
			require.True(t, r.rankChildren(0, pool, ranked[:]))
			require.Equal(t, test.wantPlan, pool.allPlans[r] != nil)
			pool.resetLocal()
			require.Zero(t, pool.searchFlags)
		})
	}
}

func TestRequestFlagsUseExistingNativeByte(t *testing.T) {
	// The old layout ended in observeRuntime and nativeBatch bools. Both request
	// modes must fit that same native byte, without adding retained pool storage.
	nativeOffset := unsafe.Offsetof(bitmapPool{}.observeRuntime) + unsafe.Sizeof(bool(false))
	oldEnd := nativeOffset + unsafe.Sizeof(bool(false))
	align := unsafe.Alignof(bitmapPool{})
	oldSize := (oldEnd + align - 1) &^ (align - 1)
	require.Equal(t, oldSize, unsafe.Sizeof(bitmapPool{}))
	require.Equal(t, nativeOffset, unsafe.Offsetof(bitmapPool{}.searchFlags))
	require.Equal(t, unsafe.Sizeof(bool(false)), unsafe.Sizeof(bitmapPool{}.searchFlags))
}

func TestSingleNativeConditionMatchesIndependentScan(t *testing.T) {
	for _, shape := range []string{"AllEQ", "AllAlias", "AllNative", "WideAllEQ"} {
		for _, slots := range []int{1, 8, 32} {
			for _, lossy := range []bool{false, true} {
				name := fmt.Sprintf("%s/slots=%d/lossy=%t", shape, slots, lossy)
				t.Run(name, func(t *testing.T) { checkSingleNativeCondition(t, shape, slots, lossy) })
			}
		}
	}
}

func checkSingleNativeCondition(t *testing.T, shape string, slots int, lossy bool) {
	t.Helper()
	rows, ids := nativeConsumerData(shape, slots)
	extra := nativeConsumerFixture{a: 511, b: 512, group: 0, op: OperatorEQ}
	rows, ids = append(rows, extra, extra), append(ids, 0, 0)
	schema := nativeConsumerSchema(shape)
	if lossy {
		// Identity-lossy coverage; pressure differentials have separate fixtures.
		schema = Lossy(schema, MemoryLimit(4<<20))
	}
	index, err := New[nativeConsumerFixture, int](schema).Build(Zip(rows, ids))
	require.NoError(t, err)
	// The repeated ID can push larger leaves beyond the native source bound.
	// The one-slot fixtures must still exercise the selected fast path.
	if !lossy && slots == 1 {
		require.True(t, index.native)
	}
	for _, key := range []int{-1, 0, 1, 511, 1024} {
		query := nativeConsumerFixture{a: key, b: (key + 1) % 1024, group: key % 7}
		want := nativeConsumerWant(shape, rows, ids, query)
		var reference []int
		index.search(query, &reference, index.pool)
		for range 2 {
			found := [][]int{{-42}}
			changed := index.Search([]nativeConsumerFixture{query}, found)
			require.Equal(t, len(reference) != 0, changed)
			require.Equal(t, append([]int{-42}, reference...), found[0])
			if lossy {
				require.Subset(t, found[0][1:], want)
			} else {
				require.Equal(t, append([]int{-42}, want...), found[0])
			}
		}
	}
}
