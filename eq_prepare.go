package ruleix

func (s *equalitySet) prepareSearch() { s.prepareSearchWith(nil) }
func (s *equalitySet) prepareSearchWith(prepared *bitmapSearchPreparation) {
	if s.bits != nil {
		prepareBitmapForSearchWith(s.bits, prepared)
	}
}
func (r *eqRule[T, V, K]) prepareSearch() { r.prepareSearchWith(nil) }
func (r *eqRule[T, V, K]) prepareSearchWith(prepared *bitmapSearchPreparation) {
	prepareBitmapForSearchWith(r.wildcard, prepared)
	r.values.ensureBitmapOffsets()
	r.values.visitBitmapSets(func(set *equalitySet) { set.prepareSearchWith(prepared) })
}
func (r *eqRule[T, V, K]) internBitmaps(interner *bitmapInterner) {
	r.wildcardSource = interner.internSource(&r.wildcard)
	r.values.ensureBitmapOffsets()
	r.values.visitBitmapSets(func(set *equalitySet) { set.internBitmaps(interner) })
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
	r.values.visitBitmapSets(func(set *equalitySet) {
		if set.source != 0 {
			set.class = classes[equalitySourcePair{wildcard: r.wildcardSource, posting: set.source}]
		}
	})
}
