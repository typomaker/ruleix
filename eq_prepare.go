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
	for i := range r.values.sets {
		r.values.sets[i].prepareSearchWith(prepared)
	}
}
func (r *eqRule[T, V, K]) internBitmaps(interner *bitmapInterner) {
	r.wildcardSource = interner.internSource(&r.wildcard)
	for i := range r.values.sets {
		r.values.sets[i].internBitmaps(interner)
	}
}
func (r *eqRule[T, V, K]) equalitySourceCount() int { return 1 + len(r.values.sets) }
func (r *eqRule[T, V, K]) visitEqualitySources(visit func(equalitySourcePair)) {
	visit(equalitySourcePair{wildcard: r.wildcardSource})
	for i := range r.values.sets {
		set := r.values.sets[i]
		if set.source != 0 {
			visit(equalitySourcePair{wildcard: r.wildcardSource, posting: set.source})
		}
	}
}
func (r *eqRule[T, V, K]) assignEqualityClasses(classes map[equalitySourcePair]uint32) {
	r.wildcardClass = classes[equalitySourcePair{wildcard: r.wildcardSource}]
	for i := range r.values.sets {
		set := &r.values.sets[i]
		if set.source != 0 {
			set.class = classes[equalitySourcePair{wildcard: r.wildcardSource, posting: set.source}]
		}
	}
}
