package ruleix

import (
	"fmt"

	"github.com/RoaringBitmap/roaring/v2"
)

type membershipSource struct {
	handle postingHandle
	single uint32
	small  []uint32
	bits   *roaring.Bitmap
}

type membershipEmitter func(func(membershipSource) error) error
type membershipComponentVisitor func(postingOwnerKey, membershipEmitter) error

func emitEqualityMemberships[K comparable](index *equalityIndex[K], emit func(membershipSource) error) error {
	for _, set := range index.sets.all() {
		source := membershipSource{handle: set.handle, single: set.single, small: set.small, bits: set.bits}
		if err := emit(source); err != nil {
			return err
		}
	}
	return nil
}

func emitOrderedMemberships[V any](index *orderedIndex[V], owner *postingComponent,
	emit func(membershipSource) error,
) error {
	if index == nil {
		return nil
	}
	offset := 0
	for _, block := range index.blocks {
		for position, item := range block.items {
			if owner == nil || offset >= len(owner.ordered) {
				return fmt.Errorf("ruleix: reverse membership owner is not prepared")
			}
			source := membershipSource{handle: owner.ordered[offset], bits: item.bits}
			if item.bits == nil {
				source.single = index.singletons[block.items[0]][position]
			}
			if err := emit(source); err != nil {
				return err
			}
			offset++
		}
	}
	return nil
}

func visitMembershipComponents[C any](root Rule[C], owners map[postingOwnerKey]*postingComponent,
	visit membershipComponentVisitor,
) error {
	return visitPostingOwners(root, func(rule Rule[C]) error {
		if provider, ok := rule.(interface {
			membershipComponents(map[postingOwnerKey]*postingComponent, membershipComponentVisitor) error
		}); ok {
			return provider.membershipComponents(owners, visit)
		}
		return nil
	})
}

func (r *eqRule[T, V, K]) membershipComponents(_ map[postingOwnerKey]*postingComponent,
	visit membershipComponentVisitor,
) error {
	return visit(postingOwnerKey{node: r.nodeID}, func(emit func(membershipSource) error) error {
		return emitEqualityMemberships(&r.values, emit)
	})
}
func (r *notRule[T, V]) membershipComponents(_ map[postingOwnerKey]*postingComponent,
	visit membershipComponentVisitor,
) error {
	return visit(postingOwnerKey{node: r.nodeID}, func(emit func(membershipSource) error) error {
		return emitEqualityMemberships(&r.values, emit)
	})
}
func visitOrderedMemberships[V any](index *orderedIndex[V], key postingOwnerKey,
	owners map[postingOwnerKey]*postingComponent, visit membershipComponentVisitor,
) error {
	return visit(key, func(emit func(membershipSource) error) error {
		return emitOrderedMemberships(index, owners[key], emit)
	})
}
func (r *orderedRule[T, V]) membershipComponents(owners map[postingOwnerKey]*postingComponent,
	visit membershipComponentVisitor,
) error {
	return visitOrderedMemberships(&r.index, postingOwnerKey{node: r.nodeID}, owners, visit)
}
func (r *betweenRule[T, V]) membershipComponents(owners map[postingOwnerKey]*postingComponent,
	visit membershipComponentVisitor,
) error {
	if err := visitOrderedMemberships(&r.from.index, postingOwnerKey{node: r.nodeID}, owners, visit); err != nil {
		return err
	}
	return visitOrderedMemberships(&r.until.index, postingOwnerKey{node: r.nodeID, part: 1}, owners, visit)
}
func (r *compareByRule[T, V]) membershipComponents(owners map[postingOwnerKey]*postingComponent,
	visit membershipComponentVisitor,
) error {
	for op, index := range r.indexes {
		key := postingOwnerKey{node: r.nodeID, part: uint8(op)}
		if err := visitOrderedMemberships(index, key, owners, visit); err != nil {
			return err
		}
	}
	return nil
}
