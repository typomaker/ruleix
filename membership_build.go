package ruleix

// Scratch is reused across components. Large raw sources do not allocate one
// slice per ID: one page is accumulated and frozen before moving to the next.
type membershipPageBuilder struct {
	entries    [membershipPageSize][]postingHandle
	singles    [membershipPageSize]postingHandle
	multi      []postingHandle
	page       uint32
	slot       uint32
	count      int
	first      postingHandle
	multiStart int
	active     bool
	column     membershipColumn
}

func (b *membershipPageBuilder) finishSlot() {
	if b.count == 0 {
		return
	}
	local := b.slot & (membershipPageSize - 1)
	if b.count == 1 {
		b.singles[local] = b.first
		b.entries[local] = b.singles[local : local+1]
	} else {
		b.entries[local] = b.multi[b.multiStart:]
	}
	b.count = 0
}

func (b *membershipPageBuilder) flush() error {
	if !b.active {
		return nil
	}
	b.finishSlot()
	page, err := prepareMembershipPage(&b.entries)
	if err != nil {
		return err
	}
	b.column.publish([]membershipPageChange{{page: b.page, next: page}})
	clear(b.entries[:])
	b.multi = b.multi[:0]
	b.active = false
	return nil
}

func (b *membershipPageBuilder) add(slot uint32, handle postingHandle) error {
	page := slot >> membershipPageShift
	if b.active && b.slot != slot {
		b.finishSlot()
	}
	if b.active && b.page != page {
		if err := b.flush(); err != nil {
			return err
		}
	}
	if !b.active {
		b.page, b.active = page, true
	}
	b.slot = slot
	if b.count == 0 {
		b.first = handle
	} else {
		if b.count == 1 {
			b.multiStart = len(b.multi)
			b.multi = append(b.multi, b.first)
		}
		b.multi = append(b.multi, handle)
	}
	b.count++
	return nil
}

func buildMembershipColumn(stream *membershipStream, emitter membershipEmitter) (membershipColumn, error) {
	stream.reset()
	if err := emitter(stream.add); err != nil {
		return membershipColumn{}, err
	}
	stream.prepare()
	var builder membershipPageBuilder
	for {
		slot, handle, found := stream.next()
		if !found {
			break
		}
		if err := builder.add(slot, handle); err != nil {
			return membershipColumn{}, err
		}
	}
	if err := builder.flush(); err != nil {
		return membershipColumn{}, err
	}
	return builder.column, nil
}

// Used for initial population and exceptional rebuilds. Ordinary updates will
// prepare only changed pages; this full builder is not yet attached to Upsert.
func buildMembershipColumns[C any](root Rule[C], owners map[postingOwnerKey]*postingComponent) (
	map[postingOwnerKey]membershipColumn, error,
) {
	columns := make(map[postingOwnerKey]membershipColumn)
	var stream membershipStream
	err := visitMembershipComponents(root, owners, func(key postingOwnerKey, emitter membershipEmitter) error {
		column, err := buildMembershipColumn(&stream, emitter)
		if err != nil {
			return err
		}
		columns[key] = column
		return nil
	})
	if err != nil {
		return nil, err
	}
	return columns, nil
}
