package ruleix

func (r *eqRule[T, V, K]) readOnlyRule(_ *ruleReadCloner[T]) Rule[T] {
	clone := *r
	clone.values = r.values.readonly()
	clone.firstGeneration = nil
	return &clone
}

func (r *notRule[T, V]) readOnlyRule(_ *ruleReadCloner[T]) Rule[T] {
	clone := *r
	clone.values = r.values.readonly()
	return &clone
}

func (r *orderedRule[T, V]) readOnlyRule(_ *ruleReadCloner[T]) Rule[T] {
	clone := *r
	clone.index = r.index.readonly()
	clone.build, clone.rebuildBlocks = nil, nil
	return &clone
}

func (r *betweenRule[T, V]) readOnlyRule(c *ruleReadCloner[T]) Rule[T] {
	clone := *r
	clone.from = c.clone(r.from).(*orderedRule[T, V])
	clone.until = c.clone(r.until).(*orderedRule[T, V])
	return &clone
}

func (r *smallBetweenRule[T, V]) readOnlyRule(c *ruleReadCloner[T]) Rule[T] {
	return &smallBetweenRule[T, V]{
		betweenRule: c.clone(r.betweenRule).(*betweenRule[T, V]), bounds: r.bounds,
	}
}

func (r *compareByRule[T, V]) readOnlyRule(_ *ruleReadCloner[T]) Rule[T] {
	clone := *r
	clone.build = nil
	clone.hints = [5]orderedBuildStatistics{}
	for operator, index := range r.indexes {
		if index != nil {
			read := index.readonly()
			clone.indexes[operator] = &read
		}
	}
	return &clone
}
