package ruleix

import "slices"

func (c *ruleReadCloner[T]) cloneAll(source *allRule[T]) *allRule[T] {
	clone := *source
	c.rules[source] = &clone
	clone.children = c.cloneRules(source.children)
	clone.execution = slices.Clone(source.execution)
	for n, operation := range source.execution {
		clone.execution[n] = allChildExecution[T]{
			posting:  readViewCapability(c, operation.posting),
			cached:   readViewCapability(c, operation.cached),
			directID: readViewCapability(c, operation.directID), directIDWork: operation.directIDWork,
			filter: readViewCapability(c, operation.filter), queryKey: readViewCapability(c, operation.queryKey),
		}
	}
	clone.queryKeyProviders = readViewCapabilities(c, source.queryKeyProviders)
	clone.planningProviders = readViewCapabilities(c, source.planningProviders)
	clone.sharedWildcardGroups = slices.Clone(source.sharedWildcardGroups)
	if source.duplicateEquality != nil {
		// Finished compilation scopes are replaced rather than mutated by the next
		// native publication. Bitmap IDs contain only immutable payload identities.
		clone.duplicateEquality = &allDuplicateEquality[T]{
			bitmapIDs: source.duplicateEquality.bitmapIDs,
			providers: readViewCapabilities(c, source.duplicateEquality.providers),
		}
	}
	return &clone
}

func (c *ruleReadCloner[T]) cloneAntonym(source *strictEqualityAntonymRule[T]) *strictEqualityAntonymRule[T] {
	clone := *source
	c.rules[source] = &clone
	clone.rules = c.cloneRules(source.rules)
	clone.left = readViewCapabilities(c, source.left)
	clone.right = readViewCapabilities(c, source.right)
	clone.leftOne = readViewCapability(c, source.leftOne)
	clone.rightOne = readViewCapability(c, source.rightOne)
	clone.queryKeyProviders = readViewCapabilities(c, source.queryKeyProviders)
	return &clone
}
