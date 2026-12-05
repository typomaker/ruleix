package ruleix

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNativeRootDispatchFactsPreserveWrappedAndDirectSearch(t *testing.T) {
	for _, shape := range []string{"EQ", "AllEQ", "AllRange", "Wildcard"} {
		rows, ids := nativeConsumerData(shape, 1)
		index, err := New[nativeConsumerFixture, int](nativeConsumerSchema(shape)).Build(Zip(rows, ids))
		require.NoError(t, err)
		require.True(t, index.native)
		original := index.root
		_, directAll := original.(*allRule[nativeConsumerFixture])
		wantBatch := false
		if _, ok := unwrapExecutionRule(original).(nativeBatchBitmapSource[nativeConsumerFixture]); ok {
			wantBatch = true
		}
		for _, wrapped := range []bool{false, true} {
			index.root = original
			if wrapped {
				index.root = &inspectionDetailsRule[nativeConsumerFixture]{child: original}
			}
			index.prepareNativeRootDispatch()
			require.Equal(t, !wrapped, index.nativeRootFlags&nativeDirectRootFlag != 0)
			require.Equal(t, wantBatch, index.nativeRootFlags&nativeBatchBitmapFlag != 0)
			require.Equal(t, directAll && !wrapped, index.nativeRootFlags&nativeDirectAllRootFlag != 0)
			for _, width := range []int{1, 100} {
				queries := make([]nativeConsumerFixture, width)
				found := make([][]int, width)
				for i := range queries {
					queries[i] = nativeConsumerFixture{a: 500, b: 500, group: i % 7}
				}
				got := index.Search(queries, found)
				var expectedAny bool
				for i, query := range queries {
					var expected []int
					for id, row := range rows {
						keyMatch := row.missing || row.a == query.a
						match := keyMatch
						if shape == "AllEQ" {
							match = keyMatch && row.group == query.group
						}
						if shape == "AllRange" {
							match = query.a >= row.a && query.b <= row.b
						}
						if match {
							expected = append(expected, ids[id])
						}
					}
					require.Equal(t, expected, found[i], "shape %s wrapped %t width %d", shape, wrapped, width)
					expectedAny = expectedAny || len(expected) > 0
				}
				require.Equal(t, expectedAny, got)
			}
		}
	}
}

func TestNativeRootDispatchFlagUsesExistingIndexPadding(t *testing.T) {
	typ := reflect.TypeFor[Index[int, int]]()
	var fields []reflect.StructField
	for i := range typ.NumField() {
		field := typ.Field(i)
		if field.Name == "nativeRootFlags" {
			continue
		}
		fields = append(fields, reflect.StructField{Name: fmt.Sprintf("Field%d", i), Type: field.Type})
	}
	require.Equal(t, reflect.StructOf(fields).Size(), typ.Size())
}
