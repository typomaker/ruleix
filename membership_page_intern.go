package ruleix

import "slices"

// Refcounts belong to the writer, not to the immutable page. Numeric pages can
// be shared within a column without retaining source keys or old generations.
type membershipPageRef struct {
	page *membershipPage
	hash uint64
	refs uint32
}

func (p *membershipPage) fingerprint() uint64 {
	hash := uint64(14695981039346656037)
	add := func(value uint64) {
		for range 8 {
			hash = (hash ^ (value & 255)) * 1099511628211
			value >>= 8
		}
	}
	add(p.base)
	add(uint64(p.width))
	add(uint64(p.present))
	if p.multi {
		add(1)
	} else {
		add(0)
	}
	for _, word := range p.words {
		add(word)
	}
	for _, offset := range p.records {
		add(uint64(offset))
	}
	for _, value := range p.data {
		hash = (hash ^ uint64(value)) * 1099511628211
	}
	return hash
}

func (p *membershipPage) same(other *membershipPage) bool {
	return p.base == other.base && p.width == other.width && p.present == other.present &&
		p.multi == other.multi && slices.Equal(p.words, other.words) &&
		slices.Equal(p.records, other.records) && slices.Equal(p.data, other.data)
}

func (c *membershipColumn) internPage(page *membershipPage, hash uint64) *membershipPageRef {
	for _, candidate := range c.pool[hash] {
		if candidate.page.same(page) {
			return candidate
		}
	}
	if c.pool == nil {
		c.pool = make(map[uint64][]*membershipPageRef)
	}
	owner := &membershipPageRef{page: page, hash: hash}
	c.pool[hash] = append(c.pool[hash], owner)
	c.peakPatterns = max(c.peakPatterns, uint32(len(c.pool)))
	return owner
}

func (c *membershipColumn) releasePage(owner *membershipPageRef) {
	if owner == nil {
		return
	}
	owner.refs--
	if owner.refs != 0 {
		return
	}
	bucket := c.pool[owner.hash]
	for index, candidate := range bucket {
		if candidate != owner {
			continue
		}
		last := len(bucket) - 1
		bucket[index], bucket[last] = bucket[last], nil
		if last == 0 {
			delete(c.pool, owner.hash)
		} else {
			bucket = bucket[:last]
			if cap(bucket) > max(8, len(bucket)*4) {
				bucket = slices.Clone(bucket)
			}
			c.pool[owner.hash] = bucket
		}
		return
	}
	panic("ruleix: reverse membership page ownership lost")
}
