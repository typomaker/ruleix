package ruleix

import (
	"cmp"
	"errors"
	"math"
	"slices"
	"testing"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/stretchr/testify/require"
)

func sourceSlotIDs(source membershipSource) []uint32 {
	if source.bits != nil {
		return source.bits.ToArray()
	}
	if source.small != nil {
		return source.small
	}
	return []uint32{source.single}
}

func TestMembershipStreamMergesTinyAndLargeSources(t *testing.T) {
	large := roaring.New()
	for id := uint32(0); id < 4096; id += 3 {
		large.Add(id)
	}
	var values []uint32
	for id := range uint32(30) {
		values = append(values, id*137)
	}
	sources := []membershipSource{
		{handle: 4, bits: large}, {handle: 2, small: values},
		{handle: 9, bits: roaring.BitmapOf(0, 1024)}, {handle: 7, single: math.MaxUint32},
		{small: []uint32{}},
	}
	var stream membershipStream
	column, err := buildMembershipColumn(&stream, func(emit func(membershipSource) error) error {
		for _, source := range sources {
			if err := emit(source); err != nil {
				return err
			}
		}
		return nil
	})
	require.NoError(t, err)
	expected := make(map[uint32][]postingHandle)
	for _, source := range sources {
		for _, slot := range sourceSlotIDs(source) {
			expected[slot] = append(expected[slot], source.handle)
		}
	}
	for slot := range uint32(5000) {
		slices.Sort(expected[slot])
		require.Equal(t, expected[slot], column.appendSlot(nil, slot))
	}
	require.Equal(t, []postingHandle{7}, column.appendSlot(nil, math.MaxUint32))
	stream.reset()
	require.Empty(t, stream.cursors)
	_, err = buildMembershipColumn(&stream, func(emit func(membershipSource) error) error {
		return emit(membershipSource{single: 0})
	})
	require.ErrorContains(t, err, "owner is not prepared")
	sentinel := errors.New("test source failed")
	_, err = buildMembershipColumn(&stream, func(func(membershipSource) error) error { return sentinel })
	require.ErrorIs(t, err, sentinel)
}

func verifyNativeMembershipColumns[C any, ID comparable](t *testing.T, ix *Index[C, ID]) {
	t.Helper()
	columns, err := buildMembershipColumns(ix.writeRoot, ix.postingOwners)
	require.NoError(t, err)
	var decodedMemberships uint64
	err = visitMembershipComponents(ix.writeRoot, ix.postingOwners,
		func(key postingOwnerKey, emitter membershipEmitter) error {
			expected := make(map[uint32][]postingHandle)
			require.NoError(t, emitter(func(source membershipSource) error {
				for _, slot := range sourceSlotIDs(source) {
					expected[slot] = append(expected[slot], source.handle)
				}
				return nil
			}))
			column := columns[key]
			for slot := range uint32(ix.values.Len() + 3) {
				slices.Sort(expected[slot])
				expected[slot] = slices.Compact(expected[slot])
				actual := column.appendSlot(nil, slot)
				decodedMemberships += uint64(len(actual))
				require.Equal(t, expected[slot], actual)
			}
			return nil
		})
	require.NoError(t, err)
	require.Equal(t, ix.TestResourceCensus().ConcreteMemberships, decodedMemberships)
}

func TestMembershipColumnsMatchNativeMultiConstraintAndLossyPostings(t *testing.T) {
	schemas := append(syncSchemas(), Lossy(All(Include(syncA), Between(syncA, syncB, cmp.Compare[int]),
		CompareBy(syncA, syncOp, cmp.Compare[int])), MemoryLimit(10000)))
	for _, schema := range schemas {
		ix, err := New[syncConstraint, int](schema).Build()
		require.NoError(t, err)
		ids, rows := make([]int, 180), make([][]syncConstraint, 180)
		for i := range ids {
			ids[i] = i
			rows[i] = []syncConstraint{{a: i, b: i + 1000, op: Operator(i % 5), missingA: i%7 == 0},
				{a: i % 11, b: 2000 + i%13, op: Operator((i + 1) % 5), missingB: i%9 == 0}}
		}
		require.NoError(t, ix.Upsert(ids, rows))
		verifyNativeMembershipColumns(t, ix)
		require.NoError(t, ix.Sync())
		require.NoError(t, ix.Upsert(ids[170:], rows[170:]))
		require.NoError(t, ix.Sync())
		verifyNativeMembershipColumns(t, ix)
		require.NoError(t, ix.Sync())
		verifyNativeMembershipColumns(t, ix)
	}
}
