package ruleix

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"math/bits"
	"slices"
)

const membershipPageShift = 10
const membershipPageSize = 1 << membershipPageShift

// A page stores reverse memberships for one component and 1024 slots. Codes
// are bit packed relative to the page minimum; uniform pages need no words.
// Multi-value slots reference ranges in a page-local shared byte pool. No keys,
// source constraints or caller-owned slices are retained. Pages are immutable
// after construction and may be prepared without changing a published column.
type membershipPage struct {
	base    uint64
	words   []uint64
	records []uint32
	data    []byte
	present uint16
	width   uint8
	multi   bool
}

func prepareMembershipPage(entries *[membershipPageSize][]postingHandle) (*membershipPage, error) {
	page := &membershipPage{}
	var codes [membershipPageSize]uint64
	var scratch []postingHandle
	var encoded []byte
	buckets := make(map[uint64][]uint32)
	for slot, handles := range entries {
		if len(handles) == 0 {
			continue
		}
		scratch = append(scratch[:0], handles...)
		slices.Sort(scratch)
		scratch = slices.Compact(scratch)
		if scratch[0] == 0 {
			return nil, fmt.Errorf("ruleix: zero reverse posting handle")
		}
		page.present++
		if len(scratch) == 1 {
			codes[slot] = uint64(scratch[0]) << 1
			continue
		}
		page.multi = true
		encoded = binary.AppendUvarint(encoded[:0], uint64(len(scratch)))
		var previous postingHandle
		for _, handle := range scratch {
			encoded = binary.AppendUvarint(encoded, uint64(handle-previous))
			previous = handle
		}
		record, err := page.internRecord(encoded, buckets)
		if err != nil {
			return nil, err
		}
		codes[slot] = uint64(record)<<1 | 1
	}
	if page.present == 0 {
		return nil, nil
	}
	if !page.multi {
		for slot := range codes {
			codes[slot] >>= 1
		}
	}
	page.base = codes[0]
	maximum := codes[0]
	for _, code := range codes {
		page.base = min(page.base, code)
		maximum = max(maximum, code)
	}
	page.width = uint8(bits.Len64(maximum - page.base))
	if page.width != 0 {
		page.words = make([]uint64, (membershipPageSize*int(page.width)+63)/64)
		for slot, code := range codes {
			page.put(uint16(slot), code-page.base)
		}
	}
	return page, nil
}

func (p *membershipPage) internRecord(encoded []byte, buckets map[uint64][]uint32) (uint32, error) {
	hash := uint64(14695981039346656037)
	for _, value := range encoded {
		hash = (hash ^ uint64(value)) * 1099511628211
	}
	for _, candidate := range buckets[hash] {
		if bytes.Equal(encoded, p.record(candidate)) {
			return candidate, nil
		}
	}
	if uint64(len(p.data))+uint64(len(encoded)) > math.MaxUint32 {
		return 0, fmt.Errorf("ruleix: reverse membership page pool exhausted")
	}
	ordinal := uint32(len(p.records))
	p.records = append(p.records, uint32(len(p.data)))
	p.data = append(p.data, encoded...)
	buckets[hash] = append(buckets[hash], ordinal)
	return ordinal, nil
}

func (p *membershipPage) record(ordinal uint32) []byte {
	end := uint32(len(p.data))
	if int(ordinal)+1 < len(p.records) {
		end = p.records[ordinal+1]
	}
	return p.data[p.records[ordinal]:end]
}

func (p *membershipPage) put(slot uint16, value uint64) {
	offset := int(slot) * int(p.width)
	word, shift := offset/64, uint(offset%64)
	p.words[word] |= value << shift
	if int(shift)+int(p.width) > 64 {
		p.words[word+1] |= value >> (64 - shift)
	}
}

func (p *membershipPage) code(slot uint16) uint64 {
	if p.width == 0 {
		return p.base
	}
	offset := int(slot) * int(p.width)
	word, shift := offset/64, uint(offset%64)
	value := p.words[word] >> shift
	if int(shift)+int(p.width) > 64 {
		value |= p.words[word+1] << (64 - shift)
	}
	return p.base + (value & ((uint64(1) << p.width) - 1))
}

func (p *membershipPage) appendSlot(destination []postingHandle, slot uint16) []postingHandle {
	if p == nil {
		return destination
	}
	code := p.code(slot)
	if code == 0 {
		return destination
	}
	if !p.multi {
		return append(destination, postingHandle(code))
	}
	if code&1 == 0 {
		return append(destination, postingHandle(code>>1))
	}
	record := p.record(uint32(code >> 1))
	count, consumed := binary.Uvarint(record)
	record = record[consumed:]
	var previous postingHandle
	for range count {
		delta, length := binary.Uvarint(record)
		record = record[length:]
		previous += postingHandle(delta)
		destination = append(destination, previous)
	}
	return destination
}
