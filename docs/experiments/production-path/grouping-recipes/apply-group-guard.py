from pathlib import Path
p=Path('batch_posting_groups.go');s=p.read_text();needle='const batchGroupHashDistinct = 16';assert needle in s
s=s.replace(needle,needle+'''

// A crowded prefix predicts expensive table probing. Reject it as a cost hint:
// the caller still completes the first group and keeps the fused bool loop.
const batchGroupProbeCollisionLimit = 4''',1)
needle='\tvar buckets [4]uint64';assert s.count(needle)==2;s=s.replace(needle,needle+'\n\tcollisions := 0')
needle='\t\tif buckets[bucket/64]&bit != 0 {';assert s.count(needle)==2
s=s.replace(needle,needle+'''
			collisions++
			if collisions == batchGroupProbeCollisionLimit {
				return false
			}''')
p.write_text(s)
