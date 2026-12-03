package ruleix

import (
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMembershipPageRoundTripsSparseAndMultiValues(t *testing.T) {
	random := rand.New(rand.NewPCG(1234, 5678))
	for _, maximum := range []uint32{1, 2, 365, 65536, math.MaxUint32} {
		var entries [membershipPageSize][]postingHandle
		for slot := range entries {
			for count := random.IntN(6); count > 0; count-- {
				handle := postingHandle(random.Uint32N(maximum) + 1)
				entries[slot] = append(entries[slot], handle)
			}
		}
		page, err := prepareMembershipPage(&entries)
		require.NoError(t, err)
		for slot, input := range entries {
			expected := slices.Clone(input)
			slices.Sort(expected)
			expected = slices.Compact(expected)
			require.Equal(t, expected, page.appendSlot(nil, uint16(slot)))
		}
	}
}

func TestMembershipPageSharesUniformNumericRecords(t *testing.T) {
	var entries [membershipPageSize][]postingHandle
	for slot := range entries {
		entries[slot] = []postingHandle{7}
	}
	page, err := prepareMembershipPage(&entries)
	require.NoError(t, err)
	require.Zero(t, page.width)
	require.Empty(t, page.words)
	require.False(t, page.multi)
	require.Equal(t, uint16(membershipPageSize), page.present)
	for slot := range entries {
		entries[slot] = []postingHandle{7, 3, 7}
	}
	page, err = prepareMembershipPage(&entries)
	require.NoError(t, err)
	require.Zero(t, page.width)
	require.True(t, page.multi)
	require.Len(t, page.records, 1)
	require.Equal(t, []postingHandle{3, 7}, page.appendSlot(nil, 1023))
	entries[0][0] = 100
	require.Equal(t, []postingHandle{3, 7}, page.appendSlot(nil, 0))
	require.Equal(t, []postingHandle{100, 3, 7}, entries[0])
}

func TestMembershipPageCrossWordAndFullHandleRange(t *testing.T) {
	var entries [membershipPageSize][]postingHandle
	entries[0] = []postingHandle{1, math.MaxUint32}
	entries[1] = []postingHandle{math.MaxUint32}
	entries[2] = []postingHandle{1}
	entries[1023] = []postingHandle{math.MaxUint32 - 1}
	page, err := prepareMembershipPage(&entries)
	require.NoError(t, err)
	require.Equal(t, uint8(33), page.width)
	for slot, handles := range entries {
		require.Equal(t, handles, page.appendSlot(nil, uint16(slot)))
	}
	entries = [membershipPageSize][]postingHandle{}
	page, err = prepareMembershipPage(&entries)
	require.NoError(t, err)
	require.Nil(t, page)
	require.Equal(t, []postingHandle{8}, page.appendSlot([]postingHandle{8}, 0))
	entries[0] = []postingHandle{0, 3}
	_, err = prepareMembershipPage(&entries)
	require.ErrorContains(t, err, "zero reverse posting handle")
}

func TestMembershipColumnStagesReplacementDeletionAndReclamation(t *testing.T) {
	var column membershipColumn
	changes := map[uint32][]postingHandle{0: {1, 2}, 1023: {3}, 2048: {math.MaxUint32}}
	pending, err := column.prepare(changes)
	require.NoError(t, err)
	require.False(t, column.hasSlot(0))
	require.Empty(t, column.appendSlot(nil, 0))
	changes[0][0] = 77
	column.publish(pending)
	require.Equal(t, []postingHandle{1, 2}, column.appendSlot(nil, 0))
	require.True(t, column.hasSlot(1023))
	require.False(t, column.hasSlot(1024))
	unchanged := column.pages[2]
	oldPage := column.pages[0].page
	pending, err = column.prepare(map[uint32][]postingHandle{0: {8}, 1023: nil})
	require.NoError(t, err)
	require.Equal(t, []postingHandle{1, 2}, column.appendSlot(nil, 0))
	column.publish(pending)
	require.Same(t, unchanged, column.pages[2])
	require.Equal(t, []postingHandle{1, 2}, oldPage.appendSlot(nil, 0))
	require.Equal(t, []postingHandle{8}, column.appendSlot(nil, 0))
	require.False(t, column.hasSlot(1023))
	_, err = column.prepare(map[uint32][]postingHandle{0: {0}})
	require.Error(t, err)
	require.Equal(t, []postingHandle{8}, column.appendSlot(nil, 0))
	pending, err = column.prepare(map[uint32][]postingHandle{0: nil, 2048: nil})
	require.NoError(t, err)
	column.publish(pending)
	require.Equal(t, membershipColumn{}, column)
}

func TestMembershipColumnReleasesHistoricalPageMap(t *testing.T) {
	var column membershipColumn
	changes := make(map[uint32][]postingHandle)
	for page := range uint32(40) {
		changes[page*membershipPageSize] = []postingHandle{postingHandle(page + 1)}
	}
	pending, err := column.prepare(changes)
	require.NoError(t, err)
	column.publish(pending)
	clear(changes)
	for page := range uint32(39) {
		changes[page*membershipPageSize] = nil
	}
	pending, err = column.prepare(changes)
	require.NoError(t, err)
	column.publish(pending)
	require.Len(t, column.pages, 1)
	require.Equal(t, uint32(1), column.peakPages)
	require.Equal(t, []postingHandle{40}, column.appendSlot(nil, 39*membershipPageSize))
}

func TestMembershipColumnSharesPagesAndDropsRetiredPatterns(t *testing.T) {
	var column membershipColumn
	var entries [membershipPageSize][]postingHandle
	for slot := range entries {
		entries[slot] = []postingHandle{3}
	}
	page, err := prepareMembershipPage(&entries)
	require.NoError(t, err)
	column.publish([]membershipPageChange{{page: 1, next: page}, {page: 7, next: page}})
	require.Same(t, column.pages[1], column.pages[7])
	require.Len(t, column.pool, 1)
	require.Equal(t, uint32(2), column.pages[1].refs)
	pending, err := column.prepare(map[uint32][]postingHandle{membershipPageSize: {4}})
	require.NoError(t, err)
	column.publish(pending)
	require.Len(t, column.pool, 2)
	require.Equal(t, uint32(1), column.pages[7].refs)
	column.publish([]membershipPageChange{{page: 7}})
	require.Len(t, column.pool, 1)
	require.Equal(t, []postingHandle{4}, column.appendSlot(nil, membershipPageSize))
	column.publish([]membershipPageChange{{page: 1}})
	require.Equal(t, membershipColumn{}, column)
}

func TestMembershipPageInterningChecksHashCollisions(t *testing.T) {
	var column membershipColumn
	first := &membershipPage{base: 3, present: membershipPageSize}
	second := &membershipPage{base: 7, present: membershipPageSize}
	a, b := column.internPage(first, 111), column.internPage(second, 111)
	require.NotSame(t, a, b)
	require.Same(t, a, column.internPage(first, 111))
	require.Len(t, column.pool[111], 2)
	a.refs, b.refs = 1, 1
	column.releasePage(a)
	require.Len(t, column.pool[111], 1)
	column.releasePage(b)
	require.Empty(t, column.pool)
}

func TestMembershipPageCollisionBucketReclaimsCapacity(t *testing.T) {
	var column membershipColumn
	var owners []*membershipPageRef
	for value := range uint64(100) {
		owner := column.internPage(&membershipPage{base: value + 1, present: membershipPageSize}, 111)
		owner.refs = 1
		owners = append(owners, owner)
	}
	for _, owner := range owners[:99] {
		column.releasePage(owner)
	}
	require.Len(t, column.pool[111], 1)
	require.LessOrEqual(t, cap(column.pool[111]), 8)
	require.Same(t, owners[99], column.pool[111][0])
}
