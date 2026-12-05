package ruleix

import (
	"cmp"
	"fmt"
	"reflect"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func TestImmutableCardinalityEncoding(t *testing.T) {
	for _, count := range []uint64{0, 1, 17, 1<<32 - 2, 1<<32 - 1, 1 << 32} {
		encoded := encodeImmutableCardinality(count)
		if count >= 1<<32-1 {
			require.Zero(t, encoded)
		} else {
			require.Equal(t, count, immutableBitmapCardinality(nil, encoded))
		}
	}
	require.Equal(t, uint64(3), immutableBitmapCardinality(roaring.BitmapOf(1, 2, 3), 0))
}

func TestImmutableEqualityPostingCounts(t *testing.T) {
	for _, size := range []int{0, 1, 32, 33, 1024} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			bits := roaring.New()
			for i := range size {
				bits.Add(uint32(i) << 16)
				bits.Add(uint32(i) << 16)
			}
			set := equalitySet{bits: bits}
			require.Equal(t, uint64(size), set.cardinality())
			set.internBitmaps(newBitmapInterner())
			set.prepareSearch()
			require.Equal(t, uint64(size), set.cardinality())
			clone := set.clone()
			clone.add(123)
			require.Equal(t, uint64(size+1), clone.cardinality())
			require.Equal(t, uint64(size), set.cardinality())
		})
	}
}

func TestImmutableWildcardCountsMatchUnprepared(t *testing.T) {
	get := func(v int) (int, bool) { return v, v >= 0 }
	for _, schema := range []Rule[int]{Include(get), GreaterOrEqual(get, cmp.Compare[int])} {
		rule := schema.newState(&nodeIDAllocator{}, nil)
		for i := range 256 {
			value := i
			if i%2 == 0 {
				value = -1
			}
			rule.insert(value, uint32(i)<<16)
		}
		estimator := rule.(cardinalityEstimator[int])
		queries := []int{-1, 0, 100, 1000}
		want := make([]uint64, len(queries))
		for i, v := range queries {
			want[i] = estimator.estimateCardinality(v)
		}
		rule.(ruleSearchPreparer).prepareSearch()
		for i, v := range queries {
			require.Equal(t, want[i], estimator.estimateCardinality(v))
		}
		rule.insert(-1, ^uint32(0))
		for i, v := range queries {
			require.Equal(t, want[i]+1, estimator.estimateCardinality(v))
		}
	}
}

func TestImmutableCountFieldsReusePadding(t *testing.T) {
	for _, value := range []any{
		eqRule[int, int, int]{}, eqRule[string, string, string]{},
		eqRule[[16]byte, [16]byte, [16]byte]{}, orderedRule[int, int]{},
	} {
		typ := reflect.TypeOf(value)
		var fields []reflect.StructField
		for i := range typ.NumField() {
			field := typ.Field(i)
			if field.Name == "wildcardCount" {
				continue
			}
			fields = append(fields, reflect.StructField{Name: fmt.Sprintf("Field%d", i), Type: field.Type})
		}
		require.Equal(t, reflect.StructOf(fields).Size(), typ.Size(), typ.String())
	}
}

func TestImmutableCountInvalidationDuringBuild(t *testing.T) {
	set := equalitySet{bits: roaring.BitmapOf(1)}
	set.internBitmaps(newBitmapInterner())
	set.add(2)
	require.Equal(t, uint64(2), set.cardinality())
	require.Zero(t, set.source)
	index := newEqualityIndex[int](0)
	index.addBitmap(0, 1)
	index.sets[0].internBitmaps(newBitmapInterner())
	index.addBitmap(0, 2)
	require.Equal(t, uint64(2), index.sets[0].cardinality())
	index.sets[0].internBitmaps(newBitmapInterner())
	incoming := newEqualitySet(3)
	incoming.addToSet(&index.sets[0])
	require.Equal(t, uint64(3), index.sets[0].cardinality())
}
