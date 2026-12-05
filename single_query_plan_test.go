package ruleix

import (
	"fmt"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

func TestSingleQuerySkipsOnlyUnreusableNarrowNativePlans(t *testing.T) {
	for _, test := range []struct {
		single, native bool
		count          int
		wantPlan       bool
	}{
		{true, true, 1, false},
		{true, true, 8, false},
		{false, true, 1, true},
		{true, false, 1, true},
		{true, true, 16, true},
	} {
		t.Run(fmt.Sprintf("single=%t/native=%t/count=%d", test.single, test.native, test.count), func(t *testing.T) {
			ids := make([]uint32, test.count)
			for i := range ids {
				ids[i] = uint32(i)
			}
			r := &allRule[int]{native: test.native, children: []Rule[int]{&countingRule{ids: ids}, &countingRule{ids: ids}}}
			r.prepareSearch()
			pool := newLocalBitmapPool(0)
			pool.singleQuery = test.single
			var ranked [2]rankedBitmap
			require.True(t, r.rankChildren(0, pool, ranked[:]))
			require.Equal(t, test.wantPlan, pool.allPlans[r] != nil)
			pool.resetLocal()
			require.False(t, pool.singleQuery)
		})
	}
}

func TestSingleQueryFlagUsesExistingPoolPadding(t *testing.T) {
	// nativeBatch was the final field before introducing singleQuery. Appending
	// the flag must not increase the aligned size of the original pool layout.
	oldEnd := unsafe.Offsetof(bitmapPool{}.nativeBatch) + unsafe.Sizeof(bool(false))
	align := unsafe.Alignof(bitmapPool{})
	oldSize := (oldEnd + align - 1) &^ (align - 1)
	require.Equal(t, oldSize, unsafe.Sizeof(bitmapPool{}))
	require.Less(t, unsafe.Offsetof(bitmapPool{}.singleQuery), oldSize)
}
