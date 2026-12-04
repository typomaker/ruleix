package ruleix

import (
	"math"
	"reflect"
	"strings"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

func TestReusableIDTypesExcludeAlternateRepresentations(t *testing.T) {
	for _, kind := range []reflect.Type{
		reflect.TypeFor[int](), reflect.TypeFor[[16]byte](), reflect.TypeFor[*int](),
		reflect.TypeFor[chan int](), reflect.TypeFor[struct {
			A int
			B *int
		}](),
	} {
		require.True(t, reusableIDType(kind), "%v", kind)
	}
	for _, kind := range []reflect.Type{
		reflect.TypeFor[string](), reflect.TypeFor[float64](), reflect.TypeFor[complex128](),
		reflect.TypeFor[[2]float64](), reflect.TypeFor[any](), reflect.TypeFor[struct{ S string }](),
	} {
		require.False(t, reusableIDType(kind), "%v", kind)
	}
}

func TestChangedConstraintPreservesLatestFloatingIDRepresentation(t *testing.T) {
	ix, err := New[int, float64](Include(func(value int) (int, bool) { return value, true })).Build()
	require.NoError(t, err)
	require.NoError(t, ix.Upsert([]float64{0}, [][]int{{1}}))
	require.NoError(t, ix.Upsert([]float64{math.Copysign(0, -1)}, [][]int{{2}}))
	found := make([][]float64, 1)
	require.True(t, ix.Search([]int{2}, found))
	require.Len(t, found[0], 1)
	require.True(t, math.Signbit(found[0][0]))
}

func TestChangedConstraintReplacesEqualStringIDBacking(t *testing.T) {
	ix, err := New[int, string](Include(func(value int) (int, bool) { return value, true })).Build()
	require.NoError(t, err)
	oldID := strings.Repeat("same", 1024)[:4]
	newID := strings.Clone(oldID)
	require.False(t, unsafe.StringData(oldID) == unsafe.StringData(newID))
	require.NoError(t, ix.Upsert([]string{oldID}, [][]int{{1}}))
	require.NoError(t, ix.Upsert([]string{newID}, [][]int{{2}}))
	found := make([][]string, 1)
	require.True(t, ix.Search([]int{2}, found))
	require.Len(t, found[0], 1)
	require.True(t, unsafe.StringData(found[0][0]) == unsafe.StringData(newID))
}

func TestFixedIDConstraintReplacementSharesIDStorage(t *testing.T) {
	ix, err := New[int, int](Include(func(value int) (int, bool) { return value, true })).Build()
	require.NoError(t, err)
	require.NoError(t, ix.Upsert([]int{1, 2}, [][]int{{1}, {2}}))
	before := ix.currentReadView()
	require.NoError(t, ix.Upsert([]int{1}, [][]int{{9}}))
	require.Same(t, before.values.frozen.root, ix.currentReadView().values.frozen.root)
	found := make([][]int, 1)
	require.True(t, before.Search([]int{1}, found))
	require.Equal(t, []int{1}, found[0])
	found[0] = nil
	require.True(t, ix.Search([]int{9}, found))
	require.Equal(t, []int{1}, found[0])
}
