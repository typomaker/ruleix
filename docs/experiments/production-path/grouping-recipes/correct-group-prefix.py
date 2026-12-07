from pathlib import Path
p=Path('batch_posting_groups.go');s=p.read_text();start=s.index('\t// The second partition');end=s.index('\ttable[batchPostingGroupBucket(second)]',start)
s=s[:start]+'''\t// Keep the captured second partition in row scratch until the first group
\t// finishes. Link only later additions; converting the prefix to links and
\t// traversing it again costs more than the saved scan for contiguous groups.
\thead := uint8(scratch.rows[len(values)-1] + 1)
\tsecondTail := uint8(scratch.rows[secondAt] + 1)
\theads[0], tails[0] = head, secondTail
\tsecond := postings[int(head)-1]
'''+s[end:]
start=s.index('\tfor group := 0; group < groups; group++ {')
s=s[:start]+'''\t// The first group's rows are now consumed. Restore the second prefix in
\t// place, then use overlap-safe copy before appending its linked suffix.
\tfor left, hi := secondAt, len(values)-1; left < hi; left, hi = left+1, hi-1 {
\t\tscratch.rows[left], scratch.rows[hi] = scratch.rows[hi], scratch.rows[left]
\t}
\tcount := copy(scratch.rows[:], scratch.rows[secondAt:len(values)])
\tfor node := next[int(secondTail)-1]; node != 0; node = next[int(node)-1] {
\t\tscratch.rows[count] = int(node) - 1
\t\tcount++
\t}
\tmatched = ix.searchBatchGroup(root, local, values, found,
\t\tscratch.rows[:count], second, anchor, strategy, scratch, work) || matched
\tfor group := 1; group < groups; group++ {
'''+s[start+len('\tfor group := 0; group < groups; group++ {\n'):]
p.write_text(s)
