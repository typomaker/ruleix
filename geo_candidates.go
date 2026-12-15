package ruleix

import "github.com/RoaringBitmap/roaring/v2"

// A probe belongs to one condition. Its vector is shared by all surviving IDs,
// while wildcard membership is independent of the validity of the point.
type geoProbe struct {
	tree     *geoTree
	wildcard *roaring.Bitmap
	q        geoVector
	valid    bool
}

type geoProbeSource[T any] interface {
	prepareGeoProbe(T) geoProbe
}

func (r *geoRule[T]) prepareGeoProbe(v T) geoProbe {
	probe := geoProbe{tree: &r.tree, wildcard: r.wildcard}
	p, ok := r.point(v)
	if ok && p.valid() {
		probe.q = p.vector()
		probe.valid = true
	}
	return probe
}

func (p *geoProbe) matches(id uint32) bool {
	return p.wildcard.Contains(id) || p.valid && p.tree.matches(p.q, id)
}

// An exact, wildcard-free equality posting supplies a complete ordered set of
// candidates. Keep the ordinary planner for large postings and complex trees.
// Other direct matchers may traverse ordered indexes, so bound their work more
// tightly than simple posting membership and geographic checks.
func (r *allRule[T]) prepareGeoCandidates() {
	r.geoLimit = 0
	if !r.directIDComplete || r.emptyKeys == 0 || len(r.children) > 8 {
		return
	}
	limit := uint16(allCheapDirectIDScanLimit)
	found := false
	for _, child := range r.children {
		switch child.(type) {
		case geoProbeSource[T]:
			found = true
		case candidatePostingResolver[T]:
		default:
			limit = batchCandidateLimit
		}
	}
	if found {
		r.geoLimit = limit
	}
}

type geoChecks struct {
	probes            [8]geoProbe
	postings          [8]candidatePosting
	other             [8]int
	nGeo, nEq, nOther int
}

// Keep the smallest exact posting as the source. All other postings,
// including any displaced source, are resolved only once per condition.
func (r *allRule[T]) geoSource(v T, checks *geoChecks) *equalitySet {
	var source *equalitySet
	for i, child := range r.children {
		switch op := child.(type) {
		case candidatePostingResolver[T]:
			set, wildcard := op.resolveCandidatePosting(v)
			if r.emptyKeys&(1<<i) != 0 {
				if set == nil {
					return nil
				}
				if source == nil || set.cardinality() < source.cardinality() {
					set, source = source, set
					if set == nil {
						continue
					}
				}
			}
			checks.postings[checks.nEq] = candidatePosting{set: set, wildcard: wildcard}
			checks.nEq++
		case geoProbeSource[T]:
			checks.probes[checks.nGeo] = op.prepareGeoProbe(v)
			checks.nGeo++
		default:
			checks.other[checks.nOther] = i
			checks.nOther++
		}
	}
	return source
}

func (c *geoChecks) matches(id uint32) bool {
	for i := range c.nEq {
		p := &c.postings[i]
		if !p.wildcard.Contains(id) && (p.set == nil || !p.set.contains(id)) {
			return false
		}
	}
	for i := range c.nGeo {
		if !c.probes[i].matches(id) {
			return false
		}
	}
	return true
}

func appendGeoCandidates[T any, ID comparable](r *allRule[T], v T, values []ID, dst *[]ID) bool {
	var checks geoChecks
	posting := r.geoSource(v, &checks)
	if posting == nil {
		return true
	}
	if posting.cardinality() > uint64(r.geoLimit) {
		return false
	}
	result := *dst
	visit := func(id uint32) bool {
		if !checks.matches(id) {
			return true
		}
		for _, i := range checks.other[:checks.nOther] {
			if !r.execution[i].directID.matchesID(v, id) {
				return true
			}
		}
		result = append(result, values[id])
		return true
	}
	if posting.bits != nil {
		posting.bits.Iterate(visit)
	} else if posting.data != nil {
		for _, id := range posting.smallIDs() {
			visit(id)
		}
	} else {
		visit(posting.single)
	}
	*dst = result
	return true
}
