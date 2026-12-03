package ruleix

func projectOrderedComponent[T, V any](rule *orderedRule[T, V], key postingOwnerKey,
	owners map[postingOwnerKey]*postingComponent, slots []uint32, added []mutationEntry[T],
	projection membershipProjection,
) error {
	return projectMembershipComponent(key, slots, added, projection, func(value T) (postingHandle, error) {
		keyValue, ok := rule.get(value)
		if !ok {
			return 0, nil
		}
		quantized := rule.build != nil && rule.build.quantized
		return orderedMembershipHandle(&rule.index, owners[key], keyValue, rule.dir, quantized)
	})
}

func (r *orderedRule[T, V]) projectMemberships(owners map[postingOwnerKey]*postingComponent,
	slots []uint32, added []mutationEntry[T], projection membershipProjection,
) error {
	return projectOrderedComponent(r, postingOwnerKey{node: r.nodeID}, owners, slots, added, projection)
}

func (r *betweenRule[T, V]) projectMemberships(owners map[postingOwnerKey]*postingComponent,
	slots []uint32, added []mutationEntry[T], projection membershipProjection,
) error {
	key := postingOwnerKey{node: r.nodeID}
	if err := projectOrderedComponent(r.from, key, owners, slots, added, projection); err != nil {
		return err
	}
	return projectOrderedComponent(r.until, postingOwnerKey{node: r.nodeID, part: 1}, owners, slots, added, projection)
}

func (r *compareByRule[T, V]) projectMemberships(owners map[postingOwnerKey]*postingComponent,
	slots []uint32, added []mutationEntry[T], projection membershipProjection,
) error {
	for operator, index := range r.indexes {
		key := postingOwnerKey{node: r.nodeID, part: uint8(operator)}
		err := projectMembershipComponent(key, slots, added, projection, func(value T) (postingHandle, error) {
			keyValue, ok := r.value(value)
			if !ok {
				return 0, nil
			}
			op, _ := r.operator(value)
			if int(op) != operator {
				return 0, nil
			}
			quantized := r.build != nil && r.build.quantized[operator]
			return orderedMembershipHandle(index, owners[key], keyValue, compareByDirection(op), quantized)
		})
		if err != nil {
			return err
		}
	}
	return nil
}
