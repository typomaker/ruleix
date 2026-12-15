package ruleix

import "math/bits"

func (p *preparedPlan[T]) lookup(anchor int, posting *equalitySet) *preparedGroup {
	if p == nil || p.anchor != anchor {
		return nil
	}
	return p.groups[posting]
}

func (p *preparedPlan[T]) operands(root *allRule[T], anchor int, buf *[7]wideOperand[T]) []wideOperand[T] {
	if p != nil && p.anchor == anchor && len(p.ops) != 0 {
		return p.ops
	}
	return buf[:wideOperands(root, anchor, buf)]
}

// A group's columns are aligned with the compile-time equality-first order.
// Empty columns preserve the ordinary mask implementation.
func (g *preparedGroup) filter(check *wideCheck, j, word int, ids []uint32, active uint64) uint64 {
	if g == nil || g.columns == nil {
		return check.filter(ids, active)
	}
	c := &g.columns[j]
	if check.geo.tree != nil {
		return c.filterGeo(&check.geo, word, ids, active)
	}
	if check.bounds != nil {
		return c.filterBetween(check, word, ids, active)
	}
	if c.wild == nil {
		return check.filter(ids, active)
	}
	matched := active & c.wild[word]
	if check.set != nil {
		for left := active &^ matched; left != 0; left &= left - 1 {
			i := bits.TrailingZeros64(left)
			if check.set.contains(ids[i]) {
				matched |= 1 << i
			}
		}
	}
	return matched
}

func (c *groupColumn) filterGeo(p *geoProbe, word int, ids []uint32, active uint64) uint64 {
	var result uint64
	if c.wild != nil {
		result = c.wild[word] & active
	}
	if !p.valid || c.blocks != nil && !c.blocks[word].contains(p.q) {
		if p.wildcard == nil || c.wild != nil {
			return result
		}
		invalid := *p
		invalid.valid = false
		return filterGeoWord(&invalid, ids, active)
	}
	if c.heads == nil {
		if c.wild == nil {
			return filterGeoWord(p, ids, active)
		}
		for left := active &^ result; left != 0; left &= left - 1 {
			i := bits.TrailingZeros64(left)
			if p.tree.matches(p.q, ids[i]) {
				result |= 1 << i
			}
		}
		return result
	}
	heads := c.heads[word*64:]
	for left := active &^ result; left != 0; left &= left - 1 {
		i := bits.TrailingZeros64(left)
		if c.wild == nil && p.wildcard != nil && p.wildcard.Contains(ids[i]) || projectedCircle(p, heads[i]) {
			result |= 1 << i
		}
	}
	return result
}

func projectedCircle(p *geoProbe, head uint32) bool {
	for link := int(head); link != 0; {
		circle := &p.tree.circles[link-1]
		if circle.contains(p.q) {
			return true
		}
		link = circle.next
	}
	return false
}

func (c *groupColumn) filterBetween(p *wideCheck, word int, ids []uint32, active uint64) uint64 {
	if c.pairs == nil && c.wild == nil && c.until == nil {
		return p.filterBounds(ids, active)
	}
	if c.pairs != nil && p.wildcard == nil && p.until == nil && active&(active+1) == 0 {
		upper, lower := p.key>>16, p.key&0xffff
		var rejected uint64
		for i, pair := range c.pairs[word*64 : word*64+bits.OnesCount64(active)] {
			a, b := uint32(uint8(pair)), uint32(pair>>8)
			rejected |= uint64(((a-1)|(upper-a)|(b-lower))>>31) << i
		}
		return active &^ rejected
	}
	var result uint64
	for ; active != 0; active &= active - 1 {
		i := bits.TrailingZeros64(active)
		id := ids[i]
		var pair uint16
		if c.pairs != nil {
			pair = c.pairs[word*64+i]
		} else if uint64(id) < uint64(len(p.bounds.keys)) {
			pair = p.bounds.values[p.bounds.keys[id]]
		}
		if c.betweenMatch(p, pair, id, word, 1<<i) {
			result |= 1 << i
		}
	}
	return result
}

func (c *groupColumn) betweenMatch(p *wideCheck, pair uint16, id uint32, word int, bit uint64) bool {
	a, b := uint16(uint8(pair)), pair>>8
	from := a != 0 && a <= uint16(p.key>>16)
	until := b >= uint16(p.key)
	if !from && p.wildcard != nil {
		if c.wild != nil {
			from = c.wild[word]&bit != 0
		} else {
			from = p.wildcard.Contains(id)
		}
	}
	if !until && p.until != nil {
		if c.until != nil {
			until = c.until[word]&bit != 0
		} else {
			until = p.until.Contains(id)
		}
	}
	return from && until
}
