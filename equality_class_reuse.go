package ruleix

// A binding token certifies the class fields currently installed in one native
// equality owner. It contains no posting keys or payloads. Nonzero size gives
// simultaneously live tokens distinct pointer identities.
type equalityClassBinding struct{ marker byte }

type equalityClassOwner struct {
	owner   equalityClassCompiler
	binding *equalityClassBinding
}

type equalityClassLayout struct {
	owners []equalityClassOwner
	count  uint32
}

type equalityClassCache struct {
	bindings map[equalityClassCompiler]*equalityClassBinding
	layouts  []equalityClassLayout
}

func (r *bitmapSourceRegistry) invalidateEqualityClasses(owner equalityClassCompiler) {
	if r != nil && r.equalityClasses != nil {
		delete(r.equalityClasses.bindings, owner)
	}
}

func (c *equalityClassCache) reuse(owners []equalityClassOwner) (uint32, bool) {
	for _, layout := range c.layouts {
		if len(layout.owners) != len(owners) {
			continue
		}
		matches := true
		for i, old := range layout.owners {
			if old.owner != owners[i].owner || old.binding != c.bindings[old.owner] {
				matches = false
				break
			}
		}
		if matches {
			return layout.count, true
		}
	}
	return 0, false
}

func compileMutableEqualityClasses[T any](rule Rule[T], registry *bitmapSourceRegistry) {
	if registry == nil {
		compileAllEqualityClasses(rule)
		return
	}
	cache := registry.equalityClasses
	if cache == nil {
		cache = &equalityClassCache{bindings: make(map[equalityClassCompiler]*equalityClassBinding)}
		registry.equalityClasses = cache
	}
	var next []equalityClassLayout
	compileEqualityClassLayouts(rule, cache, &next)
	// Keep only the current schema layouts and their binding tokens. Hidden
	// operands and removed groups cannot pin historical leaves or payloads.
	bindings := make(map[equalityClassCompiler]*equalityClassBinding)
	for _, layout := range next {
		for _, owner := range layout.owners {
			bindings[owner.owner] = cache.bindings[owner.owner]
		}
	}
	cache.bindings, cache.layouts = bindings, next
}

func compileEqualityClassLayouts[T any](rule Rule[T], cache *equalityClassCache, next *[]equalityClassLayout) {
	if observed, ok := rule.(*inspectedRuntimeRule[T]); ok {
		compileEqualityClassLayouts(observed.child, cache, next)
		return
	}
	all, ok := rule.(*allRule[T])
	if !ok {
		return
	}
	for _, child := range all.children {
		compileEqualityClassLayouts(child, cache, next)
	}
	var owners []equalityClassOwner
	for _, child := range all.children {
		if owner, ok := unwrapExecutionRule(child).(equalityClassCompiler); ok {
			owners = append(owners, equalityClassOwner{owner: owner})
		}
	}
	if len(owners) == 0 {
		all.compiledEqualityClasses = true
		all.equalityClassCount = 0
		return
	}
	count, reused := cache.reuse(owners)
	if reused {
		all.compiledEqualityClasses, all.equalityClassCount = true, count
	} else {
		compileEqualityClassesForAll(all)
		for _, owner := range owners {
			cache.bindings[owner.owner] = &equalityClassBinding{}
		}
	}
	for i := range owners {
		owners[i].binding = cache.bindings[owners[i].owner]
	}
	*next = append(*next, equalityClassLayout{owners: owners, count: all.equalityClassCount})
}
