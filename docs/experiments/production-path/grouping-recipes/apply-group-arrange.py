from pathlib import Path
R=Path('/private/tmp/ruleix-production-path')
Path('batch_posting_groups.go').write_bytes((R/'batch_posting_arrange.go.txt').read_bytes())
Path('batch_posting_pair.go').unlink()
p=Path('search_batch.go');s=p.read_text();s=s.replace('used     [batchWidth]bool','used     [batchWidth]uint8 // Short flags or wide group ends; rewritten before use.')
old='''return batchMixedPostingGroups(ix, root, local, values, found,
				anchor, strategy, scratch, work, count, row)'''
assert old in s
s=s.replace(old,'''groups := batchArrangePostingGroups(postings, &scratch.rows, &scratch.used, count, row, work)
            matched, from := false, 0
            for group := 0; group < groups; group++ {
                end := int(scratch.used[group])
                groupRows := rows[from:end]
                matched = ix.searchBatchGroup(root, local, values, found, groupRows,
                    postings[groupRows[0]], anchor, strategy, scratch, work) || matched
                from = end
            }
            return matched''');p.write_text(s)
for name in ['batch_short.go','batch_dispatch_experiment_test.go']:
 p=Path(name);s=p.read_text().replace('if used[first] ||','if used[first] != 0 ||').replace('if !used[i] &&','if used[i] == 0 &&').replace('used[i], rows[n] = true, i','used[i], rows[n] = 1, i');p.write_text(s)
