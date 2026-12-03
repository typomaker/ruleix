package ruleix

import (
	"math/bits"

	"github.com/RoaringBitmap/roaring/v2"
)

// TestResourceCensus counts logical owners, not interned bitmap objects. A shared
// payload still needs distinct logical reverse references for distinct postings.
type TestResourceCensus struct {
	LiveIDs, Slots, Components, Postings     uint64
	ConcreteMemberships, WildcardMemberships uint64
	PackedHandleBits                         uint64
}

func (ix *Index[C, ID]) TestResourceCensus() TestResourceCensus {
	ix.mu.RLock()
	defer ix.mu.RUnlock()
	out := TestResourceCensus{LiveIDs: ix.live.GetCardinality(), Slots: uint64(ix.values.Len())}
	seen := make(map[Rule[C]]bool)
	var visit func(Rule[C])
	visit = func(rule Rule[C]) {
		if seen[rule] {
			return
		}
		seen[rule] = true
		switch r := rule.(type) {
		case *allRule[C]:
			for _, child := range r.children {
				visit(child)
			}
		case *inspectRule[C]:
			visit(r.child)
		case *inspectionDetailsRule[C]:
			visit(r.child)
		case *streamingAdaptiveLeaf[C]:
			visit(r.child)
		default:
			rule.(interface{ testResourceCensus(*TestResourceCensus) }).testResourceCensus(&out)
		}
	}
	visit(ix.writeRoot)
	return out
}

func (s *TestResourceCensus) wildcard(bits *roaring.Bitmap) {
	s.Components++
	if bits != nil {
		s.WildcardMemberships += bits.GetCardinality()
	}
}

func censusEquality[K comparable](s *TestResourceCensus, values *equalityIndex[K]) {
	s.Components++
	postings, memberships := s.Postings, s.ConcreteMemberships
	defer func() { s.packedLowerBound(s.Postings-postings, s.ConcreteMemberships-memberships) }()
	values.visit(func(_ K, set *equalitySet) {
		s.Postings++
		s.ConcreteMemberships += set.cardinality()
	})
}

func censusOrdered[V any](s *TestResourceCensus, index *orderedIndex[V]) {
	s.Components++
	postings, memberships := s.Postings, s.ConcreteMemberships
	defer func() { s.packedLowerBound(s.Postings-postings, s.ConcreteMemberships-memberships) }()
	for _, block := range index.blocks {
		s.Postings += uint64(len(block.items))
		if ids, compact := index.singletons[block.items[0]]; compact {
			s.ConcreteMemberships += uint64(len(ids))
			continue
		}
		for _, item := range block.items {
			s.ConcreteMemberships += item.bits.GetCardinality()
		}
	}
}

func (r *eqRule[T, V, K]) testResourceCensus(s *TestResourceCensus) {
	s.wildcard(r.wildcard)
	censusEquality(s, &r.values)
}
func (r *notRule[T, V]) testResourceCensus(s *TestResourceCensus) { censusEquality(s, &r.values) }
func (r *orderedRule[T, V]) testResourceCensus(s *TestResourceCensus) {
	s.wildcard(r.wildcard)
	censusOrdered(s, &r.index)
}
func (r *betweenRule[T, V]) testResourceCensus(s *TestResourceCensus) {
	r.from.testResourceCensus(s)
	r.until.testResourceCensus(s)
}
func (r *compareByRule[T, V]) testResourceCensus(s *TestResourceCensus) {
	s.wildcard(r.wildcard)
	for _, index := range r.indexes {
		if index != nil {
			censusOrdered(s, index)
		} else {
			s.Components++
		}
	}
}
func (r *matchAllRule[T]) testResourceCensus(s *TestResourceCensus) { s.wildcard(r.bits) }

// This is an optimistic payload lower bound, excluding masks, delimiters,
// directory, capacity and fragmentation; it is not an implemented codec.
func (s *TestResourceCensus) packedLowerBound(postings, memberships uint64) {
	if postings > 1 {
		s.PackedHandleBits += uint64(bits.Len64(postings-1)) * memberships
	}
}
