package ruleix

import "unsafe"

const _ uint8 = batchWidth
const batchGroupRowBits = 8
const batchGroupRowMask = 1<<batchGroupRowBits - 1
const batchPostingGroupBuckets = 256

// Cost hints, not semantic limits. Small/low-diversity chunks keep the fused
// legacy loop. Prefix diversity and spread diversity have different costs:
// alternating groups benefit earlier than long contiguous runs. A negative sample
// is conservative and may leave a profitable unsampled distribution unchanged.
const batchGroupHashMinRows = 64
const batchGroupPrefixDistinct = 4
const batchGroupSpreadDistinct = 16

// A crowded prefix predicts expensive table probing. Reject it as a cost hint:
// the caller still completes the first group and keeps the fused bool loop.
const batchGroupPrefixCollisionLimit = 2
const batchGroupSpreadCollisionLimit = 4

// The caller supplies its first nonempty posting. A negative result is the
// completed first group size, negated, and its captured posting. Returning it
// keeps the caller from retaining the old reference across preparation.
// Every later nonempty row has a fresh
// mark; prefix nil marks are irrelevant. Single groups need no outer scan.
func batchPreparePostingGroups(
	postings []*equalitySet, firstRow int, first *equalitySet,
	rows *[batchWidth]int, used *[batchWidth]bool, work *batchWork,
) (int, *equalitySet) {
	count := 1
	rows[0], used[firstRow] = firstRow, true
	for row := firstRow + 1; row < len(postings); row++ {
		posting := postings[row]
		if posting == first {
			used[row] = true
			rows[count] = row
			count++
			continue
		}
		if posting == nil {
			continue
		}
		used[row] = false
		if len(postings) >= batchGroupHashMinRows && batchDiversePostingChunk(postings, firstRow, count, row, work) {
			return batchArrangeHashedPostingGroups(postings, rows, count, row, work), nil
		}
		// Prefix rows already belong to this group. Finish only the suffix;
		// assigning each mark also replaces a separate whole-buffer clear.
		for i := row + 1; i < len(postings); i++ {
			same := postings[i] == first
			used[i] = same
			if same {
				rows[count] = i
				count++
			}
		}
		return -count, first
	}
	postings[0] = first
	rows[0] |= count << batchGroupRowBits
	return 1, nil
}

func batchDiversePostingChunk(postings []*equalitySet, firstRow, firstRun, secondRow int, work *batchWork) bool {
	if work != nil {
		work.peakScratchBytes = max(work.peakScratchBytes,
			uint64(unsafe.Sizeof(batchScratch{})+
				(batchGroupPrefixDistinct+batchGroupSpreadDistinct)*unsafe.Sizeof((*equalitySet)(nil))+64))
	}
	if firstRun > 1 {
		return batchSpreadPostingDiversity(postings, firstRow)
	}
	var seen [batchGroupPrefixDistinct]*equalitySet
	var buckets [4]uint64
	collisions := 0
	seen[0], seen[1] = postings[firstRow], postings[secondRow]
	for _, posting := range seen[:2] {
		bucket := batchPostingGroupBucket(posting)
		buckets[bucket/64] |= uint64(1) << (bucket % 64)
	}
	count := 2
	for row := secondRow + 1; row < len(postings); row++ {
		posting := postings[row]
		if posting == nil {
			continue
		}
		bucket := batchPostingGroupBucket(posting)
		bit := uint64(1) << (bucket % 64)
		if buckets[bucket/64]&bit != 0 {
			collisions++
			if collisions == batchGroupPrefixCollisionLimit {
				return false
			}
			for _, prior := range seen[:count] {
				if posting == prior {
					// A leading long second group can hide many later groups. Other
					// early repeats retain the cheap loop without another full probe.
					return count <= 2 && batchSpreadPostingDiversity(postings, firstRow)
				}
			}
		}
		buckets[bucket/64] |= bit
		seen[count] = posting
		count++
		if count == len(seen) {
			return true
		}
	}
	return false
}

func batchSpreadPostingDiversity(postings []*equalitySet, firstRow int) bool {
	var seen [batchGroupSpreadDistinct]*equalitySet
	var buckets [4]uint64
	collisions := 0
	span := len(postings) - firstRow
	for sample := range seen {
		row := firstRow + (sample*span+batchGroupSpreadDistinct-1)/batchGroupSpreadDistinct
		if row >= len(postings) || postings[row] == nil {
			return false
		}
		posting := postings[row]
		bucket := batchPostingGroupBucket(posting)
		bit := uint64(1) << (bucket % 64)
		if buckets[bucket/64]&bit != 0 {
			collisions++
			if collisions == batchGroupSpreadCollisionLimit {
				return false
			}
			for _, prior := range seen[:sample] {
				if posting == prior {
					return false
				}
			}
		}
		buckets[bucket/64] |= bit
		seen[sample] = posting
	}
	return true
}

// Grouping needs only immutable posting identity and row ordinals, independent
// of condition/ID types. Compact representatives into already processed slots:
// a group's ordinal never exceeds its first input row. Filters run after return,
// so this metadata does not coexist with operand scratch or generic forwarding.
func batchArrangeHashedPostingGroups(
	postings []*equalitySet, rows *[batchWidth]int,
	firstCount, start int, work *batchWork,
) int {
	var table [batchPostingGroupBuckets]uint8
	var classes, sizes [batchWidth]uint8
	if work != nil {
		work.peakScratchBytes = max(work.peakScratchBytes,
			uint64(unsafe.Sizeof(batchScratch{})+unsafe.Sizeof(table)+unsafe.Sizeof(classes)+unsafe.Sizeof(sizes)))
	}
	first, second := postings[rows[0]], postings[start]
	postings[0], postings[1] = first, second
	table[batchPostingGroupBucket(second)] = 1
	classes[start], sizes[0] = 1, 1
	groups, lastGroup, last := 1, 0, second
	for row := start + 1; row < len(postings); row++ {
		posting := postings[row]
		if posting == nil {
			continue
		}
		if posting == first {
			rows[firstCount] = row
			firstCount++
			continue
		}
		group := lastGroup
		if posting != last {
			bucket := batchPostingGroupBucket(posting)
			for {
				code := table[bucket]
				if code == 0 {
					group = groups
					groups++
					postings[group+1] = posting
					table[bucket] = uint8(group + 1)
					break
				}
				if postings[int(code)] == posting {
					group = int(code) - 1
					break
				}
				bucket = (bucket + 1) & (batchPostingGroupBuckets - 1)
			}
			last, lastGroup = posting, group
		}
		classes[row] = uint8(group + 1)
		sizes[group]++
	}
	end := firstCount
	table[0] = uint8(end)
	for group := 0; group < groups; group++ {
		count := int(sizes[group])
		sizes[group] = uint8(end)
		end += count
		table[group+1] = uint8(end)
	}
	for row := start; row < len(postings); row++ {
		if code := classes[row]; code != 0 {
			group := int(code) - 1
			rows[sizes[group]] = row
			sizes[group]++
		}
	}
	// Classification no longer needs table buckets. Reuse those bytes for ends,
	// then tag each first row until its group is consumed. The caller clears the
	// tag before passing row ordinals to any filter. Keep bool marks unchanged:
	// uint8 marks add branches in Go 1.27 arm64's fallback scan.
	from := 0
	for _, end := range table[:groups+1] {
		rows[from] |= int(end) << batchGroupRowBits
		from = int(end)
	}
	return groups + 1
}

func batchPostingGroupBucket(posting *equalitySet) uintptr {
	address := uintptr(unsafe.Pointer(posting))
	return (address>>4 ^ address>>12) & (batchPostingGroupBuckets - 1)
}
