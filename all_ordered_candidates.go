package ruleix

import (
	"github.com/RoaringBitmap/roaring/v2"
	"math/bits"
)

// Keep arbitrary comparator values inside their concrete ordered rule. A mask
// avoids boxing a captured value or retaining a closure across interface calls.
// This optional capability does not admit ordered leaves to Typed batch masks.
type orderedCandidateOperand[T any] interface {
	filterOrderedCandidates(T, [2 * allCandidateScanLimit]uint32, uint64) uint64
}

func (r *orderedRule[T, V]) filterOrderedCandidates(v T, ids [2 * allCandidateScanLimit]uint32, active uint64) uint64 {
	if active != 0 && active&(active-1) == 0 {
		if r.matchesID(v, ids[bits.TrailingZeros64(active)]) {
			return active
		}
		return 0
	}
	var captured bool
	var query orderedCandidateRange
	var matched uint64
	for pending := active; pending != 0; pending &= pending - 1 {
		slot := bits.TrailingZeros64(pending)
		id := ids[slot]
		if r.wildcard.Contains(id) {
			matched |= uint64(1) << slot
			continue
		}
		if !captured {
			captured = true
			if value, ok := r.get(v); ok {
				query = r.index.prepareCandidateRange(value, r.dir == lessThan, r.inclusive)
			}
		}
		if r.index.matchesCandidateRange(query, id) {
			matched |= uint64(1) << slot
		}
	}
	return matched
}

// Query-dependent boundaries are prepared lazily once, never at Build. The
// descriptor borrows immutable postings and contains no comparator value.
type orderedCandidateRange struct {
	block, lo, hi, first, last int
}

func (i *orderedIndex[V]) prepareCandidateRange(value V, ascending, inclusive bool) orderedCandidateRange {
	if len(i.blocks) == 0 {
		return orderedCandidateRange{}
	}
	boundary := i.blockFor(value)
	block := &i.blocks[boundary]
	lo, hi := 0, len(block.items)
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		order := i.compare(block.items[mid].value, value)
		if order < 0 || (inclusive != ascending && order == 0) {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	if ascending {
		return orderedCandidateRange{block: boundary, lo: lo, hi: len(block.items), first: boundary + 1, last: len(i.blocks)}
	}
	return orderedCandidateRange{block: boundary, hi: lo, last: boundary}
}

//nolint:nestif // Keep native, whole-bitmap and partial-bitmap membership lanes adjacent.
func (i *orderedIndex[V]) matchesCandidateRange(query orderedCandidateRange, id uint32) bool {
	if query.lo < query.hi {
		block := &i.blocks[query.block]
		if native := i.nativeBlock(query.block); native != nil {
			if native.contains(query.lo, query.hi, id) {
				return true
			}
		} else if query.lo == 0 && query.hi == len(block.items) {
			if block.bits.Contains(id) {
				return true
			}
		} else {
			for pos := query.lo; pos < query.hi; pos++ {
				at := pos
				if query.lo == 0 {
					at = query.hi - 1 - pos
				}
				if block.items[at].bits.Contains(id) {
					return true
				}
			}
		}
	}
	return i.blockRangeContains(query.first, query.last, id)
}

// Apply exactly the established operand order to the surviving IDs. No child
// prepares until an ID reaches it; rejected IDs never reach a later operand.
func (r *allRule[T]) filterOrderedAllCandidates(
	v T, ids []uint32, active uint64, remaining []rankedBitmap, pool *bitmapPool,
) uint64 {
	for _, child := range remaining {
		if active == 0 {
			break
		}
		if child.bits == nil {
			if ordered, ok := r.childExecution(child.childIdx).directID.(orderedCandidateOperand[T]); ok {
				// Pass primitive IDs by value: an interface slice argument would
				// make the caller's bounded stack buffer escape to the heap.
				var slots [2 * allCandidateScanLimit]uint32
				copy(slots[:], ids)
				active = ordered.filterOrderedCandidates(v, slots, active)
				continue
			}
		}
		var posting nativePosting
		var wildcard *roaring.Bitmap
		ready := false
		if child.bits == nil && r.native {
			posting, wildcard, ready = resolveNativePosting(r.children[child.childIdx], v, pool)
		}
		for pending := active; pending != 0; pending &= pending - 1 {
			slot := bits.TrailingZeros64(pending)
			id := ids[slot]
			var matched bool
			if child.bits != nil {
				matched = child.bits.Contains(id)
			} else if ready {
				matched = wildcard != nil && wildcard.Contains(id) || posting.contains(id)
			} else {
				matched = r.matchesChildID(child.childIdx, v, id, pool)
			}
			if !matched {
				active &^= uint64(1) << slot
			}
		}
	}
	return active
}
