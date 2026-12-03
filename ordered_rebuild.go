package ruleix

import "github.com/RoaringBitmap/roaring/v2"

type orderedMergeCandidate struct {
	position         int
	cardinality      uint64
	postingFootprint uint64
}

func roundedOrderedBoundary[V any](index *orderedIndex[V], value V, upward bool) V {
	if len(index.blocks) == 0 {
		return value
	}
	blockIndex := index.blockFor(value)
	block := &index.blocks[blockIndex]
	position := index.searchBlock(block, value)
	if position < len(block.items) && index.compare(block.items[position].value, value) == 0 {
		return block.items[position].value
	}
	if upward {
		if position < len(block.items) {
			return block.items[position].value
		}
		if blockIndex+1 < len(index.blocks) {
			return index.blocks[blockIndex+1].items[0].value
		}
		return value
	}
	if position > 0 {
		return block.items[position-1].value
	}
	if blockIndex > 0 {
		previous := index.blocks[blockIndex-1].items
		return previous[len(previous)-1].value
	}
	return value
}

func bestOrderedMerge[V any](index *orderedIndex[V], _ direction) (orderedMergeCandidate, bool) {
	// TODO: Compare build-only merge depth for new edge keys and a quality floor
	// that can make an otherwise impossible hard limit fail explicitly.
	var previous *orderedItem[V]
	var previousID uint32
	previousPosition := -1
	position := 0
	best := orderedMergeCandidate{position: -1}
	for _, block := range index.blocks {
		for pi, current := range block.items {
			var currentID uint32
			if current.bits == nil {
				currentID = index.singletons[block.items[0]][pi]
			}
			if previous != nil {
				cardinality := orderedPostingCardinality(previous.bits) + orderedPostingCardinality(current.bits) -
					compactIntersection(previous, previousID, current, currentID)
				footprint := orderedPostingBytes(previous.bits) + orderedPostingBytes(current.bits)
				if best.position < 0 || cardinality < best.cardinality ||
					cardinality == best.cardinality && footprint > best.postingFootprint {
					best = orderedMergeCandidate{
						position: previousPosition, cardinality: cardinality, postingFootprint: footprint,
					}
				}
			}
			previous, previousPosition, previousID = current, position, currentID
			position++
		}
	}
	return best, best.position >= 0
}

func betterOrderedMerge(
	candidate orderedMergeCandidate, candidateOK bool,
	current orderedMergeCandidate, currentOK bool,
) bool {
	return candidateOK && (!currentOK || candidate.cardinality < current.cardinality ||
		candidate.cardinality == current.cardinality && candidate.postingFootprint > current.postingFootprint)
}

func rebuildOrderedBoundaries[V any](index *orderedIndex[V], dir direction) orderedIndex[V] {
	selected, ok := bestOrderedMerge(index, dir)
	if !ok {
		return index.cloneBuild()
	}
	return rebuildSelectedOrderedBoundary(index, dir, selected)
}

func rebuildSelectedOrderedBoundary[V any](
	index *orderedIndex[V], dir direction, selected orderedMergeCandidate,
) orderedIndex[V] {
	return rebuildSelectedOrderedBoundaryInto(index, dir, selected, nil)
}

func rebuildSelectedOrderedBoundaryInto[V any](
	index *orderedIndex[V], dir direction, selected orderedMergeCandidate, blocks []orderedBlock[V],
) orderedIndex[V] {
	if hydrated := index.hydrateMergeBlocks(selected.position); hydrated != index {
		return rebuildSelectedOrderedBoundaryInto(hydrated, dir, selected, blocks)
	}
	currentAccounting := orderedQuantizedBuildAccounting(index)
	next := *index
	if cap(blocks) < len(index.blocks) {
		blocks = make([]orderedBlock[V], len(index.blocks))
	} else {
		blocks = blocks[:len(index.blocks)]
	}
	copy(blocks, index.blocks)
	next.blocks = blocks
	next.headersShared = false
	next.metadataPrepared, next.rangesPrepared = false, false
	next.blockPrefix = nil
	next.rangeBlocks = nil
	next.routing = orderedRouting{}
	leftBlock, leftPosition := orderedItemPosition(index, selected.position)
	rightBlock, rightPosition := orderedItemPosition(index, selected.position+1)
	left := index.blocks[leftBlock].items[leftPosition]
	right := index.blocks[rightBlock].items[rightPosition]
	boundary := left.value
	if dir == lessThan {
		boundary = right.value
	}
	bits := snapshotPosting(left.bits)
	bits.Or(right.bits)
	preparePrivatePosting(bits)
	merged := &orderedItem[V]{value: boundary, bits: bits}

	if leftBlock == rightBlock {
		oldAccounting := orderedBlockBuildAccounting(index.blocks[leftBlock])
		items := append([]*orderedItem[V](nil), index.blocks[leftBlock].items...)
		items[leftPosition] = merged
		items = append(items[:rightPosition], items[rightPosition+1:]...)
		next.blocks[leftBlock] = orderedBlock[V]{items: items, bits: aggregateOrderedItems(items)}
		next.buildAccounting = addOrderedBuildAccounting(
			subtractOrderedBuildAccounting(currentAccounting, oldAccounting),
			orderedBlockBuildAccounting(next.blocks[leftBlock]),
		)
		next.accountingValid = true
		return next
	}

	oldAccounting := addOrderedBuildAccounting(
		orderedBlockBuildAccounting(index.blocks[leftBlock]),
		orderedBlockBuildAccounting(index.blocks[rightBlock]),
	)
	leftItems := append([]*orderedItem[V](nil), index.blocks[leftBlock].items...)
	rightItems := append([]*orderedItem[V](nil), index.blocks[rightBlock].items...)
	if dir == greaterThan {
		leftItems[leftPosition] = merged
		rightItems = append(rightItems[:rightPosition], rightItems[rightPosition+1:]...)
	} else {
		leftItems = append(leftItems[:leftPosition], leftItems[leftPosition+1:]...)
		rightItems[rightPosition] = merged
	}
	next.blocks[leftBlock] = orderedBlock[V]{items: leftItems, bits: aggregateOrderedItems(leftItems)}
	next.blocks[rightBlock] = orderedBlock[V]{items: rightItems, bits: aggregateOrderedItems(rightItems)}
	if len(leftItems) == 0 {
		next.blocks = append(next.blocks[:leftBlock], next.blocks[leftBlock+1:]...)
	} else if len(rightItems) == 0 {
		next.blocks = append(next.blocks[:rightBlock], next.blocks[rightBlock+1:]...)
	}
	newAccounting := orderedBuildAccounting{}
	if len(leftItems) != 0 {
		newAccounting = addOrderedBuildAccounting(newAccounting, orderedBlockBuildAccounting(next.blocks[leftBlock]))
	}
	if len(rightItems) != 0 {
		rightIndex := rightBlock
		if len(leftItems) == 0 {
			rightIndex--
		}
		newAccounting = addOrderedBuildAccounting(newAccounting, orderedBlockBuildAccounting(next.blocks[rightIndex]))
	}
	next.buildAccounting = addOrderedBuildAccounting(
		subtractOrderedBuildAccounting(currentAccounting, oldAccounting), newAccounting,
	)
	next.accountingValid = true
	return next
}

func recycleOrderedBlocks[V any](blocks []orderedBlock[V]) []orderedBlock[V] {
	clear(blocks)
	return blocks[:0]
}

func orderedItemPosition[V any](index *orderedIndex[V], position int) (int, int) {
	for blockIndex, block := range index.blocks {
		if position < len(block.items) {
			return blockIndex, position
		}
		position -= len(block.items)
	}
	return -1, -1
}

func aggregateOrderedItems[V any](items []*orderedItem[V]) *roaring.Bitmap {
	if len(items) == 1 {
		return items[0].bits
	}
	bits := roaring.New()
	for _, item := range items {
		bits.Or(item.bits)
	}
	preparePrivatePosting(bits)
	return bits
}
