import subprocess
from pathlib import Path
p=Path('search_batch.go');s=subprocess.check_output(['git','show','HEAD:search_batch.go'],text=True)
s=s.replace('used     [batchWidth]bool','used     [batchWidth]uint8') if 'used     [batchWidth]bool' in s else s
# Preserve the scratch declaration from the already measured uint8 implementation.
current=p.read_text();a=s.index('type batchScratch struct');b=s.index('\n}',a)+2;ca=current.index('type batchScratch struct');cb=current.index('\n}',ca)+2;s=s[:a]+current[ca:cb]+s[b:]
s=s.replace('\tclear(scratch.used[:])\n\tpostings :=','\tpostings :=',1)
needle='\tmatched := false\n\tused, rows := scratch.used[:], scratch.rows[:]'
replacement='''	// Keep classification independent of condition/ID types and leave the legacy
	// scan/filter loop intact when a bounded probe cannot justify arranging rows.
	groups := batchPreparePostingGroups(postings, &scratch.rows, &scratch.used, work)
	if groups > 0 {
		matched, from := false, 0
		for group, posting := range postings[:groups] {
			end := int(scratch.used[group])
			matched = ix.searchBatchGroup(root, local, values, found,
				scratch.rows[from:end], posting, anchor, strategy, scratch, work) || matched
			from = end
		}
		return matched
	}
	clear(scratch.used[:])
	matched := false
	used, rows := scratch.used[:], scratch.rows[:]'''
assert needle in s;s=s.replace(needle,replacement,1).replace('if used[first] ||','if used[first] != 0 ||').replace('if !used[i] &&','if used[i] == 0 &&').replace('used[i], rows[n] = true, i','used[i], rows[n] = 1, i');p.write_text(s)
p=Path('batch_posting_groups.go');s=p.read_text();at=s.index('func batchDiversePostingChunk')
s=s[:at]+'''// A zero result means that the caller should use its original fused loop.
// A single group (including nil gaps) needs no marks or repeated outer scan.
func batchPreparePostingGroups(postings []*equalitySet, rows *[batchWidth]int, ends *[batchWidth]uint8, work *batchWork) int {
	count := 0
	var first *equalitySet
	for row, posting := range postings {
		if posting == nil {
			continue
		}
		if first == nil {
			first = posting
		}
		if posting != first {
			if len(postings) >= batchGroupHashMinRows && batchDiversePostingChunk(postings, rows[0], count, row, work) {
				return batchArrangeHashedPostingGroups(postings, rows, ends, count, row, work)
			}
			return 0
		}
		rows[count] = row
		count++
	}
	if count == 0 {
		return 0
	}
	postings[0], ends[0] = first, uint8(count)
	return 1
}

'''+s[at:]
# Hash bits avoid quadratic exact comparisons in the sixteen-sample proof.
# Bucket collisions still receive exact pointer checks, so they cannot invent diversity.
s=s.replace('var seen [batchGroupHashDistinct]*equalitySet','var seen [batchGroupHashDistinct]*equalitySet\n\tvar buckets [4]uint64')
s=s.replace('count := 2','''for _, posting := range seen[:2] {
		bucket := batchPostingGroupBucket(posting)
		buckets[bucket/64] |= uint64(1) << (bucket % 64)
	}
	count := 2''',1)
s=s.replace('''		for _, prior := range seen[:count] {
			if posting == prior {''','''		bucket := batchPostingGroupBucket(posting)
		bit := uint64(1) << (bucket % 64)
		if buckets[bucket/64]&bit != 0 {
			for _, prior := range seen[:count] {
				if posting == prior {''',1)
s=s.replace('''return count <= 2 && batchSpreadPostingDiversity(postings, firstRow)
			}
		}
		seen[count]''','''return count <= 2 && batchSpreadPostingDiversity(postings, firstRow)
				}
			}
		}
		buckets[bucket/64] |= bit
		seen[count]''',1)
s=s.replace('''		for _, prior := range seen[:sample] {
			if posting == prior {
				return false
			}
		}
		seen[sample]''','''		bucket := batchPostingGroupBucket(posting)
		bit := uint64(1) << (bucket % 64)
		if buckets[bucket/64]&bit != 0 {
			for _, prior := range seen[:sample] {
				if posting == prior {
					return false
				}
			}
		}
		buckets[bucket/64] |= bit
		seen[sample]''',1)
s=s.replace('2*batchGroupHashDistinct*unsafe.Sizeof((*equalitySet)(nil))','2*batchGroupHashDistinct*unsafe.Sizeof((*equalitySet)(nil))+64')
p.write_text(s)
