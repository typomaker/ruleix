from pathlib import Path
p=Path('search_batch.go');s=p.read_text();old='\tgroups := batchPreparePostingGroups(postings, &scratch.rows, &scratch.used, work)';assert old in s
s=s.replace(old,'''\t// Find the first live posting here so an all-empty chunk needs no helper call.
	firstRow := 0
	var firstPosting *equalitySet
	for firstRow < len(postings) {
		firstPosting = postings[firstRow]
		if firstPosting != nil {
			break
		}
		firstRow++
	}
	if firstRow == len(postings) {
		return false
	}
	groups := batchPreparePostingGroups(postings, firstRow, firstPosting, &scratch.rows, &scratch.used, work)''',1)
s=s.replace('scratch.rows[:-groups], postings[scratch.rows[0]], anchor, strategy, scratch, work)','scratch.rows[:-groups], firstPosting, anchor, strategy, scratch, work)',1);p.write_text(s)
p=Path('batch_posting_groups.go');s=p.read_text();a=s.index('// A negative result');b=s.index('\nfunc batchDiversePostingChunk',a)
s=s[:a]+'''// The caller supplies its first nonempty posting. A negative result is the
// completed first group size, negated. Every later nonempty row has a fresh
// mark; prefix nil marks are irrelevant. Single groups need no outer scan.
func batchPreparePostingGroups(
	postings []*equalitySet, firstRow int, first *equalitySet,
	rows *[batchWidth]int, used *[batchWidth]bool, work *batchWork,
) int {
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
			return batchArrangeHashedPostingGroups(postings, rows, count, row, work)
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
		return -count
	}
	postings[0] = first
	rows[0] |= count << batchGroupRowBits
	return 1
}
''' +s[b:];p.write_text(s)
