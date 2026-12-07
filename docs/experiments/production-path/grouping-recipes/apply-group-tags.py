import subprocess
from pathlib import Path
for f in ['batch_short.go','batch_dispatch_experiment_test.go']:
 Path(f).write_bytes(subprocess.check_output(['git','show','HEAD:'+f]))
p=Path('search_batch.go');s=p.read_text();parent=subprocess.check_output(['git','show','HEAD:search_batch.go'],text=True);a=s.index('type batchScratch struct');b=s.index('\n}',a)+2;pa=parent.index('type batchScratch struct');pb=parent.index('\n}',pa)+2;s=s[:a]+parent[pa:pb]+s[b:]
s=s.replace('postings, &scratch.rows, &scratch.used, work','postings, &scratch.rows, work').replace('if groups > 0 {','if groups >= 0 {').replace('for group, posting := range postings[:groups] {\n\t\t\tend := int(scratch.used[group])','for _, posting := range postings[:groups] {\n\t\t\tend := scratch.rows[from] >> batchGroupRowBits\n\t\t\tscratch.rows[from] &= batchGroupRowMask')
s=s.replace('if used[first] != 0 ||','if used[first] ||').replace('if used[i] == 0 &&','if !used[i] &&').replace('used[i], rows[n] = 1, i','used[i], rows[n] = true, i');p.write_text(s)
p=Path('batch_posting_groups.go');s=p.read_text().replace('const _ uint8 = batchWidth','const _ uint8 = batchWidth\nconst batchGroupRowBits = 8\nconst batchGroupRowMask = 1<<batchGroupRowBits - 1')
s=s.replace('// A zero result means that the caller should use its original fused loop.','// A negative result means that the caller should use its original fused loop.').replace('rows *[batchWidth]int, ends *[batchWidth]uint8, work *batchWork,','rows *[batchWidth]int, work *batchWork,')
s=s.replace('batchArrangeHashedPostingGroups(postings, rows, ends, count, row, work)','batchArrangeHashedPostingGroups(postings, rows, count, row, work)')
s=s.replace('\t\t\treturn 0\n\t\t}\n\t\trows[count]', '\t\t\treturn -1\n\t\t}\n\t\trows[count]',1)
s=s.replace('postings[0], ends[0] = first, uint8(count)','postings[0] = first\n\trows[0] |= count << batchGroupRowBits')
s=s.replace('postings []*equalitySet, rows *[batchWidth]int, ends *[batchWidth]uint8,','postings []*equalitySet, rows *[batchWidth]int,')
s=s.replace('ends[0] = uint8(end)','table[0] = uint8(end)').replace('ends[group+1] = uint8(end)','table[group+1] = uint8(end)')
s=s.replace('\treturn groups + 1','''	// Classification no longer needs table buckets. Reuse those bytes for ends,
	// then tag each first row until its group is consumed. The caller clears the
	// tag before passing row ordinals to any filter. Keep bool marks unchanged:
	// uint8 marks add branches in Go 1.27 arm64's fallback scan.
	from := 0
	for _, end := range table[:groups+1] {
		rows[from] |= int(end) << batchGroupRowBits
		from = int(end)
	}
	return groups + 1''')
s=s.replace('reuses the existing','reuses the existing')
p.write_text(s)
