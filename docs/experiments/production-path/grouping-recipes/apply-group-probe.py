from pathlib import Path
p=Path('search_batch.go');s=p.read_text();start=s.index('\t\tif current != posting {',s.index('func (ix *Index[C, ID]) searchBatchChunk'));end=s.index('\n\t\trows[count] = row',start)
s=s[:start]+'''\t\tif current != posting {
            if len(postings) >= batchGroupHashMinRows &&
                batchDiversePostingChunk(postings, rows[0], count, row, work) {
                groups := batchArrangeHashedPostingGroups(postings, &scratch.rows, &scratch.used, count, row, work)
                matched, from := false, 0
                for group, sourcePosting := range postings[:groups] {
                    end := int(scratch.used[group])
                    matched = ix.searchBatchGroup(root, local, values, found, rows[from:end],
                        sourcePosting, anchor, strategy, scratch, work) || matched
                    from = end
                }
                return matched
            }
            // No marks exist yet: reuse the captured first run and omit used
            // checks for this first group's suffix. Its known mismatch is skipped.
            clear(scratch.used[:])
            used := scratch.used[:]
            for i := row + 1; i < len(postings); i++ {
                if postings[i] == posting {
                    rows[count] = i
                    count++
                    used[i] = 1
                }
            }
            matched := ix.searchBatchGroup(root, local, values, found,
                rows[:count], posting, anchor, strategy, scratch, work)
            // The prefix contains only the completed first group and nils.
            // Remaining groups retain the original fused grouping/filter loop.
            for first := row; first < len(postings); first++ {
                if used[first] != 0 || postings[first] == nil { continue }
                n := 0
                for i := first; i < len(postings); i++ {
                    if used[i] == 0 && postings[i] == postings[first] {
                        used[i], rows[n] = 1, i
                        n++
                    }
                }
                matched = ix.searchBatchGroup(root, local, values, found,
                    rows[:n], postings[first], anchor, strategy, scratch, work) || matched
            }
            return matched
        }'''+s[end:]
needle='func (ix *Index[C, ID]) searchBatchChunk('
s=s.replace(needle,'//nolint:gocognit // Keep the measured small-group filter loop inline without generic forwarding.\n'+needle,1)
p.write_text(s)
