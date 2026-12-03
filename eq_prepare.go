package ruleix

func (s *equalitySet) prepareSearch() { s.prepareSearchWith(nil) }
func (s *equalitySet) prepareSearchWith(prepared *bitmapSearchPreparation) {
	if s.bits != nil {
		prepareBitmapForSearchWith(s.bits, prepared)
	}
}
func (r *eqRule[T, V, K]) prepareSearch() { r.prepareSearchWith(nil) }
func (r *eqRule[T, V, K]) prepareSearchWith(prepared *bitmapSearchPreparation) {

	incremental := prepared.owns(r)
	if !r.wildcardPrepared {
		prepareBitmapForSearchWith(r.wildcard, prepared)
		r.wildcardPrepared = true
	}
	r.values.prepareSources(prepared, incremental)
}
func (r *eqRule[T, V, K]) internBitmaps(interner *bitmapInterner) {
	incremental := interner.registry.owns(r)
	if !incremental || r.wildcardSource == 0 || r.values.dirtyBitmaps != nil {
		interner.registry.invalidateEqualityClasses(r)
	}
	if !incremental || r.wildcardSource == 0 {
		interner.preparation.markWildcard(r)
		r.wildcardSource = interner.internSource(&r.wildcard, r.wildcardPrepared)
		r.wildcardPrepared = true
	} else {
		interner.countUnchangedSingleton(r.wildcard)
	}
	r.values.internSources(interner, incremental)
}

func (r *eqRule[T, V, K]) equalitySourceCount() int {
	count := 1
	if r.values.bitmapReady {
		if r.values.bitmapOffsets != nil {
			count += int(r.values.bitmapOffsets.GetCardinality())
		}
	} else {
		r.values.visitBitmapSets(func(*equalitySet) { count++ })
	}
	return count
}
func (r *eqRule[T, V, K]) visitEqualitySources(visit func(equalitySourcePair)) {
	visit(equalitySourcePair{wildcard: r.wildcardSource})
	r.values.visitBitmapSets(func(set *equalitySet) {
		if set.source != 0 {
			visit(equalitySourcePair{wildcard: r.wildcardSource, posting: set.source})
		}
	})
}
func (r *eqRule[T, V, K]) assignEqualityClasses(classes map[equalitySourcePair]uint32) {
	r.wildcardClass = classes[equalitySourcePair{wildcard: r.wildcardSource}]
	r.values.editBitmapSets(func(set *equalitySet) {
		if set.source != 0 {
			set.class = classes[equalitySourcePair{wildcard: r.wildcardSource, posting: set.source}]
		}
	})
}
