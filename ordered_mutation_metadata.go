package ruleix

import (
	"slices"

	"github.com/RoaringBitmap/roaring/v2"
)

// Called on a detached exact leaf only when its parent remains executable.
func prepareOrderedMutationMetadata[V any](old, current *orderedIndex[V], ranges bool) {
	if old == nil {
		old = &orderedIndex[V]{}
	}
	if !current.metadataPrepared {
		current.prepareMutationMetadata(old)
	}
	if ranges && !current.rangesPrepared {
		current.prepareMutationRanges(old)
	}
}

// Aggregate identity is reusable even when keys within a block changed. Reuse
// the actual old pointer, not its representation-dependent checksum on a new
// bitmap. Published source containers and metadata remain read-only here.
func (i *orderedIndex[V]) prepareMutationMetadata(old *orderedIndex[V]) {
	for bi := range min(len(i.blocks), len(old.blocks)) {
		block, previous := &i.blocks[bi], &old.blocks[bi]
		if len(block.items) > 1 && block.bits != previous.bits && block.bits.Equals(previous.bits) {
			block.bits = previous.bits
		}
	}
	i.prepareMutationPrefix(old)
	if old.metadataPrepared && i.sameRoutingBounds(old) {
		i.routing = old.routing
	} else {
		i.routing = orderedRouting{}
		i.prepareRouting()
	}
	i.metadataPrepared = true
}

func (i *orderedIndex[V]) prepareMutationPrefix(old *orderedIndex[V]) {
	usable := old.metadataPrepared && len(old.blockPrefix) == len(old.blocks)+1
	shared := usable && len(i.blocks) == len(old.blocks)
	prefix := old.blockPrefix
	if !shared {
		prefix = make([]uint64, len(i.blocks)+1)
	}
	var sum uint64
	for bi, block := range i.blocks {
		var cardinality uint64
		if usable && bi < len(old.blocks) && block.bits == old.blocks[bi].bits {
			cardinality = old.blockPrefix[bi+1] - old.blockPrefix[bi]
		} else {
			cardinality = block.bits.GetCardinality()
		}
		sum += cardinality
		if shared && prefix[bi+1] != sum {
			prefix = slices.Clone(prefix)
			shared = false
		}
		if !shared {
			prefix[bi+1] = sum
		}
	}
	i.blockPrefix = prefix
}

func (i *orderedIndex[V]) sameRoutingBounds(old *orderedIndex[V]) bool {
	if len(i.blocks) != len(old.blocks) {
		return false
	}
	if len(i.blocks) == 0 {
		return true
	}
	if i.compare(i.blocks[0].items[0].value, old.blocks[0].items[0].value) != 0 {
		return false
	}
	for bi, block := range i.blocks {
		previous := old.blocks[bi]
		if i.compare(block.items[len(block.items)-1].value, previous.items[len(previous.items)-1].value) != 0 {
			return false
		}
	}
	return true
}

func (i *orderedIndex[V]) prepareMutationRanges(old *orderedIndex[V]) {
	i.rangesPrepared = true
	if len(i.blocks) < orderedRangeBlockSize*2 {
		i.rangeBlocks = nil
		return
	}
	count := len(i.blocks) / orderedRangeBlockSize
	shared := old.rangesPrepared && len(old.rangeBlocks) == count
	ranges := old.rangeBlocks
	if !shared {
		ranges = make([]orderedRangeBlock, count)
	}
	for group := range count {
		first := group * orderedRangeBlockSize
		var next orderedRangeBlock
		if old.rangesPrepared && group < len(old.rangeBlocks) &&
			old.rangeBlocks[group].first == first && i.sameRangeMembers(old, first) {
			next = old.rangeBlocks[group]
		} else {
			bits := roaring.New()
			for bi := first; bi < first+orderedRangeBlockSize; bi++ {
				bits.Or(i.blocks[bi].bits)
			}
			prepareBitmapForSearch(bits)
			next = orderedRangeBlock{first: first, bits: bits}
		}
		if shared && (ranges[group].first != next.first || ranges[group].bits != next.bits) {
			ranges = slices.Clone(ranges)
			shared = false
		}
		if !shared {
			ranges[group] = next
		}
	}
	i.rangeBlocks = ranges
}

func (i *orderedIndex[V]) sameRangeMembers(old *orderedIndex[V], first int) bool {
	if first+orderedRangeBlockSize > len(old.blocks) {
		return false
	}
	for bi := first; bi < first+orderedRangeBlockSize; bi++ {
		if i.blocks[bi].bits != old.blocks[bi].bits {
			return false
		}
	}
	return true
}
