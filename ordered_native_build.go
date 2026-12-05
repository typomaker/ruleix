package ruleix

import (
	"github.com/RoaringBitmap/roaring/v2"
	"slices"
	"unsafe"
)

type nativeBuildPlan struct {
	owners map[*roaring.Bitmap]uint32
	apply  []func()
	bytes  uint64
}

// The cost gate counts a canonical bitmap only when every owner will release it.
// This also rejects sparse directories and heavily shared postings that would
// merely acquire extra native copies while their original bitmap remains live.
func compactNativeRules[T any](r Rule[T], interner *bitmapInterner) bool {
	plan := nativeBuildPlan{owners: make(map[*roaring.Bitmap]uint32)}
	collectNativeRules(r, &plan)
	freed := uint64(0)
	for bits, owners := range plan.owners {
		if owners == interner.references(bits) {
			freed += uint64(unsafe.Sizeof(roaring.Bitmap{})) + bits.GetSizeInBytes()
		}
	}
	if plan.bytes == 0 || freed <= plan.bytes+plan.bytes/8 {
		return false
	}
	for _, apply := range plan.apply {
		apply()
	}
	return true
}
func collectNativeRules[T any](r Rule[T], plan *nativeBuildPlan) {
	r = unwrapExecutionRule(r)
	if all, ok := r.(*allRule[T]); ok {
		for _, child := range all.children {
			collectNativeRules(child, plan)
		}
		return
	}
	if collector, ok := r.(interface{ collectNative(*nativeBuildPlan) }); ok {
		collector.collectNative(plan)
	}
}
func (r *orderedRule[T, V]) collectNative(plan *nativeBuildPlan) { r.index.collectNative(plan, true) }
func (r *compareByRule[T, V]) collectNative(plan *nativeBuildPlan) {
	used := 0
	for _, index := range r.indexes {
		if index != nil {
			used++
		}
	}
	if used != 1 {
		return
	}
	before := len(plan.apply)
	for op, index := range r.indexes {
		if index != nil {
			index.collectNative(plan, op != int(OperatorEQ))
		}
	}
	wildcardCard := r.wildcard.GetCardinality()
	if len(plan.apply) > before && r.nativeEqualityOnly() && wildcardCard > 0 && wildcardCard <= 256 {
		plan.bytes += r.wildcard.GetCardinality()*4 + 24
	}
}
func (i *orderedIndex[V]) collectNative(plan *nativeBuildPlan, monotone bool) {
	if i.native != nil {
		return
	}
	active := false
	for bi, b := range i.blocks {
		if len(b.items) < 2 {
			continue
		}
		total, lists := uint64(0), uint64(0)
		eligible := true
		for _, item := range b.items {
			n := item.bits.GetCardinality()
			if n == 0 || n > 8 {
				eligible = false
				break
			}
			total += n
			if n > 1 {
				lists += n
			}
		}
		if !eligible || total != b.bits.GetCardinality() {
			continue
		}
		if monotone && !nativeMonotoneBlock(b) {
			continue
		}
		if !active {
			plan.bytes += uint64(len(i.blocks))*8 + uint64(unsafe.Sizeof(orderedNativeIndex{}))
			active = true
		}
		if monotone {
			plan.bytes += uint64(len(b.items)+1) * 2
		}
		plan.bytes += uint64(unsafe.Sizeof(orderedNativeBlock{})) + uint64(len(b.items))*8 + total*5 + lists*4 + 64
		for _, item := range b.items {
			plan.owners[item.bits]++
		}
		plan.apply = append(plan.apply, func() { i.packNativeBlock(bi, int(total), int(lists), monotone) })
	}
}
func (i *orderedIndex[V]) packNativeBlock(bi, total, lists int, monotone bool) {
	if i.native != nil && i.native.blocks[bi] != nil {
		return
	}
	if i.native == nil {
		i.native = &orderedNativeIndex{blocks: make([]*orderedNativeBlock, len(i.blocks))}
	}
	b := &i.blocks[bi]
	n := &orderedNativeBlock{
		descriptors: make([]uint64, len(b.items)), slots: make([]uint32, 0, lists),
		ids: b.bits.ToArray(), positions: make([]uint8, total), aggregate: b.bits,
	}
	for pos, item := range b.items {
		count := item.bits.GetCardinality()
		word := count << 32
		if count == 1 {
			id := item.bits.Minimum()
			word |= uint64(id)
			offset, _ := slices.BinarySearch(n.ids, id)
			n.positions[offset] = uint8(pos)
		} else {
			word |= uint64(len(n.slots))
			item.bits.Iterate(func(id uint32) bool {
				n.slots = append(n.slots, id)
				offset, _ := slices.BinarySearch(n.ids, id)
				n.positions[offset] = uint8(pos)
				return true
			})
		}
		n.descriptors[pos] = word
		item.bits = nil
	}
	if monotone {
		n.prefix = make([]uint16, len(b.items)+1)
		for pos, word := range n.descriptors {
			n.prefix[pos+1] = n.prefix[pos] + uint16(word>>32)
		}
	}
	i.native.blocks[bi] = n
}

func nativeMonotoneBlock[V any](block orderedBlock[V]) bool {
	ascending, descending := true, true
	for pos := 1; pos < len(block.items); pos++ {
		previous, current := block.items[pos-1].bits, block.items[pos].bits
		ascending = ascending && previous.Maximum() < current.Minimum()
		descending = descending && previous.Minimum() > current.Maximum()
	}
	return ascending || descending
}
