package ruleix

// Adaptive planning can cache an unselected next representation. Published
// indexes retain only current postings, never speculative future generations.
func releaseMutablePreparation[C any](rule Rule[C]) {
	switch r := rule.(type) {
	case *allRule[C]:
		for _, child := range r.children {
			releaseMutablePreparation(child)
		}
	case *inspectRule[C]:
		releaseMutablePreparation(r.child)
	case *inspectionDetailsRule[C]:
		releaseMutablePreparation(r.child)
	case *streamingAdaptiveLeaf[C]:
		r.nextApply = nil
		r.nextUsage, r.nextUsagePrepared, r.nextUsageOK = 0, false, false
		releaseMutablePreparation(r.child)
	default:
		if leaf, ok := rule.(interface{ releaseUpdateScratch() }); ok {
			leaf.releaseUpdateScratch()
		}
	}
}

func (r *orderedRule[T, V]) releaseUpdateScratch() { r.rebuildBlocks = nil }
func (r *betweenRule[T, V]) releaseUpdateScratch() {
	r.from.releaseUpdateScratch()
	r.until.releaseUpdateScratch()
}
