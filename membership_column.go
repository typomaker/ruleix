package ruleix

// membershipColumn is writer-owned. Component presence is stored transposed in
// its per-slot codes, avoiding a dense mask or record locator for every live ID.
// Wildcard presence can reuse the existing wildcard bitmap. The column is not
// yet connected to Index; owner integration must publish it with handle changes.
type membershipColumn struct {
	pages        map[uint32]*membershipPageRef
	pool         map[uint64][]*membershipPageRef
	peakPages    uint32
	peakPatterns uint32
}

type membershipPageChange struct {
	page uint32
	next *membershipPage
}

func (c *membershipColumn) appendSlot(destination []postingHandle, slot uint32) []postingHandle {
	owner := c.pages[slot>>membershipPageShift]
	if owner == nil {
		return destination
	}
	return owner.page.appendSlot(destination, uint16(slot&(membershipPageSize-1)))
}

func (c *membershipColumn) hasSlot(slot uint32) bool {
	page := c.pages[slot>>membershipPageShift]
	return page != nil && page.page.code(uint16(slot&(membershipPageSize-1))) != 0
}

// prepare replaces only pages containing changed slots. Decoded temporary
// slices belong to this operation, never to the caller or the published column.
func (c *membershipColumn) prepare(changes map[uint32][]postingHandle) ([]membershipPageChange, error) {
	grouped := make(map[uint32][]uint32)
	for slot := range changes {
		page := slot >> membershipPageShift
		grouped[page] = append(grouped[page], slot)
	}
	pending := make([]membershipPageChange, 0, len(grouped))
	for page, slots := range grouped {
		var entries [membershipPageSize][]postingHandle
		var previous *membershipPage
		if owner := c.pages[page]; owner != nil {
			previous = owner.page
		}
		var decoded []postingHandle
		for offset := range entries {
			start := len(decoded)
			decoded = previous.appendSlot(decoded, uint16(offset))
			entries[offset] = decoded[start:]
		}
		for _, slot := range slots {
			entries[slot&(membershipPageSize-1)] = changes[slot]
		}
		next, err := prepareMembershipPage(&entries)
		if err != nil {
			return nil, err
		}
		pending = append(pending, membershipPageChange{page: page, next: next})
	}
	return pending, nil
}

func (c *membershipColumn) publish(changes []membershipPageChange) {
	for _, change := range changes {
		previous := c.pages[change.page]
		if change.next == nil {
			c.releasePage(previous)
			delete(c.pages, change.page)
			continue
		}
		next := c.internPage(change.next, change.next.fingerprint())
		next.refs++
		if c.pages == nil {
			c.pages = make(map[uint32]*membershipPageRef)
		}
		c.pages[change.page] = next
		c.releasePage(previous)
	}
	c.peakPages = max(c.peakPages, uint32(len(c.pages)))
	if len(c.pages) == 0 {
		*c = membershipColumn{}
		return
	}
	if c.peakPages > 8 && uint32(len(c.pages))*4 < c.peakPages {
		pages := make(map[uint32]*membershipPageRef, len(c.pages))
		for id, page := range c.pages {
			pages[id] = page
		}
		c.pages = pages
		c.peakPages = uint32(len(pages))
	}
	if c.peakPatterns > 8 && uint32(len(c.pool))*4 < c.peakPatterns {
		pool := make(map[uint64][]*membershipPageRef, len(c.pool))
		for hash, bucket := range c.pool {
			pool[hash] = bucket
		}
		c.pool = pool
		c.peakPatterns = uint32(len(pool))
	}

}
