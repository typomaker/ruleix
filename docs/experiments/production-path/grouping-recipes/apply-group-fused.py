from pathlib import Path
p=Path('search_batch.go');s=p.read_text();s=s.replace('batchPreparePostingGroups(postings, &scratch.rows, work)','batchPreparePostingGroups(postings, &scratch.rows, &scratch.used, work)')
s=s.replace('''	clear(scratch.used[:])
	matched := false
	used, rows := scratch.used[:], scratch.rows[:]''','''	// The helper has completed the first group and rewritten every later mark.
	// Consume it once, then retain the original bool-marked loop for other groups.
	matched := ix.searchBatchGroup(root, local, values, found,
		scratch.rows[:-groups], postings[scratch.rows[0]], anchor, strategy, scratch, work)
	used, rows := scratch.used[:], scratch.rows[:]''',1)
p.write_text(s)
p=Path('batch_posting_groups.go');s=p.read_text();s=s.replace('// A negative result means that the caller should use its original fused loop.','// A negative result is the completed first group size, negated. Every later\n// nonempty row has a fresh mark; prefix nil marks are irrelevant to filtering.')
s=s.replace('postings []*equalitySet, rows *[batchWidth]int, work *batchWork,','postings []*equalitySet, rows *[batchWidth]int, used *[batchWidth]bool, work *batchWork,',1)
s=s.replace('''		if posting != first {
			if len(postings)''','''		if posting != first {
			used[row] = false
			if len(postings)''',1)
s=s.replace('''			return -1
		}
		rows[count] = row''','''			// Prefix rows already belong to this group. Finish only the suffix;
			// assigning each mark also replaces a separate whole-buffer clear.
			for i := row + 1; i < len(postings); i++ {
				same := postings[i] == first
				used[i] = same
				if same {
					rows[count] = i
					count++
				}
			}
			return -count
		}
		used[row] = true
		rows[count] = row''',1)
p.write_text(s)
