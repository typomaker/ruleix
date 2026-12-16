package ruleix

import "math/bits"

// If an exact column is a partition, its keys can index the shared result.
// One owner per ID is a Build proof, never inferred from sampled queries.
type geoPartition struct {
	anchor int
	slot   []uint8
	keys   map[*equalitySet]uint8
}

func (r *allRule[T]) partitionPoints(n int) {
	if r.geoBatch == 0 || n > geoWordLimit {
		return
	}
	geo := r.children[r.geoBatch-1].(*geoRule[T])
	p := geo.tree.post
	if p == &reuseTreePostings || p.features&geoReuse == 0 || p.broad {
		return
	}
	anchor, sets := groupAnchor(r)
	if len(sets) < 2 || len(sets) > 256 {
		return
	}
	part := &geoPartition{anchor: anchor, slot: make([]uint8, n), keys: make(map[*equalitySet]uint8, len(sets))}
	seen := make([]bool, n)
	var ids []uint32
	for i := range sets {
		part.keys[&sets[i]] = uint8(i)
		ids = batchPostingIDs(&sets[i], ids[:0])
		for _, id := range ids {
			if seen[id] {
				return
			}
			seen[id] = true
			part.slot[id] = uint8(i)
		}
	}
	for _, ok := range seen {
		if !ok {
			return
		}
	}
	p.partition = part
}

// Reverse enumeration and prepending give ascending IDs in each bucket.
// The links are one-based and bounded by geoWordLimit.
func (s *pointScratch) split(part *geoPartition, words []uint64, next []uint16) {
	clear(s.first[:len(part.keys)])
	for j := len(words) - 1; j >= 0; j-- {
		for mask := words[j]; mask != 0; {
			i := bits.Len64(mask) - 1
			mask &^= 1 << i
			id := j*64 + i
			k := part.slot[id]
			next[id], s.first[k] = s.first[k], uint16(id+1)
		}
	}
}

func (ix *Index[C, ID]) partitionRows(root *allRule[C], geo int, part *geoPartition, values []C, found [][]ID,
	rows []int, s *pointScratch, next []uint16) bool {
	source := root.children[part.anchor].(candidateMaskSource[C])
	var ops [6]wideOperand[C]
	count := 0
	order := root.residuals(part.anchor)
	for _, i := range order[:len(root.children)-1] {
		if int(i) != geo {
			ops[count] = root.children[i].(wideOperand[C])
			count++
		}
	}
	matched := false
	var last *equalitySet
	var start uint16
	for _, row := range rows {
		v := values[row]
		posting := source.candidateMaskPosting(v)
		if posting == nil {
			continue
		}
		if posting != last {
			start = s.first[part.keys[posting]]
			last = posting
		}
		if start == 0 {
			continue
		}
		matched = ix.filterPointBucket(v, &found[row], ops[:count], s, start, next) || matched
	}
	return matched
}

func (ix *Index[C, ID]) filterPointBucket(
	v C, dst *[]ID, ops []wideOperand[C], s *pointScratch, head uint16, next []uint16,
) bool {
	matched := false
	for head != 0 {
		ids := s.ids[:0]
		for head != 0 && len(ids) < 64 {
			ids = append(ids, uint32(head-1))
			head = next[head-1]
		}
		mask := batchAllBits(len(ids))
		for _, op := range ops {
			check := op.prepareWide(v)
			mask = check.filter(ids, mask)
			if mask == 0 {
				break
			}
		}
		for ; mask != 0; mask &= mask - 1 {
			*dst = append(*dst, ix.values[ids[bits.TrailingZeros64(mask)]])
			matched = true
		}
	}
	return matched
}
