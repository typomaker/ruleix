package ruleix

import "slices"

// One memo covers plain/observed roots, capabilities and exclusions, preserving
// physical aliases without retaining an edge back to a mutable native leaf.
type ruleReadCloner[T any] struct {
	rules map[Rule[T]]Rule[T]
}

func (c *ruleReadCloner[T]) clone(rule Rule[T]) Rule[T] {
	if rule == nil {
		return nil
	}
	if c.rules == nil {
		c.rules = make(map[Rule[T]]Rule[T])
	}
	if previous, exists := c.rules[rule]; exists {
		return previous
	}
	var result Rule[T]
	switch r := rule.(type) {
	case *allRule[T]:
		result = c.cloneAll(r)
	case *strictEqualityAntonymRule[T]:
		result = c.cloneAntonym(r)
	case *matchAllRule[T]:
		clone := *r
		result = &clone
	case *inspectedRuntimeRule[T]:
		clone := *r
		clone.child = c.clone(r.child)
		clone.aliases = slices.Clone(r.aliases)
		result = &clone
	case *inspectRule[T]:
		clone := *r
		clone.child = c.clone(r.child)
		result = &clone
	case *inspectionDetailsRule[T]:
		clone := *r
		clone.child = c.clone(r.child)
		result = &clone
	case *lossyRule[T]:
		clone := *r
		clone.child = c.clone(r.child)
		result = &clone
	case *streamingAdaptiveLeaf[T]:
		result = &streamingAdaptiveLeaf[T]{child: c.clone(r.child), approximate: r.approximate}
	default:
		result = rule.(interface {
			readOnlyRule(*ruleReadCloner[T]) Rule[T]
		}).readOnlyRule(c)
	}
	c.rules[rule] = result
	return result
}

func (c *ruleReadCloner[T]) cloneRules(rules []Rule[T]) []Rule[T] {
	if rules == nil {
		return nil
	}
	result := make([]Rule[T], len(rules))
	for n, rule := range rules {
		result[n] = c.clone(rule)
	}
	return result
}

func readViewCapability[T, P any](c *ruleReadCloner[T], source P) P {
	if any(source) == nil {
		return source
	}
	return any(c.clone(any(source).(Rule[T]))).(P)
}

func readViewCapabilities[T, P any](c *ruleReadCloner[T], source []P) []P {
	if source == nil {
		return nil
	}
	result := make([]P, len(source))
	for n, capability := range source {
		result[n] = readViewCapability(c, capability)
	}
	return result
}

func (c *ruleReadCloner[T]) cloneExclusions(source []exclusionRule[T]) []exclusionRule[T] {
	if source == nil {
		return nil
	}
	result := make([]exclusionRule[T], len(source))
	for n, rule := range source {
		if observed, ok := rule.(*inspectedExclusionRule[T]); ok {
			result[n] = &inspectedExclusionRule[T]{
				child: readViewCapability(c, observed.child), metrics: observed.metrics,
			}
		} else {
			result[n] = readViewCapability(c, rule)
		}
	}
	return result
}
