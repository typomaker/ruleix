package ruleix

import "slices"

// Capture exactly once for a whole public Search batch. Read views never load
// their owner's newer version while executing a request.
func (ix *Index[C, ID]) currentReadView() *Index[C, ID] {
	if view := ix.published.Load(); view != nil {
		return view
	}
	return ix
}

func (ix *Index[C, ID]) searchOwner() *Index[C, ID] {
	if ix.readOwner != nil {
		return ix.readOwner
	}
	return ix
}

// Called by the serialized writer after compilation/preparation, before this
// view is visible. Construct explicitly: an Index contains used mutexes/pools.
func (ix *Index[C, ID]) captureReadView() *Index[C, ID] {
	cloner := &ruleReadCloner[C]{}
	view := &Index[C, ID]{
		root: cloner.clone(ix.root), observedRoot: cloner.clone(ix.observedRoot),
		rootMetrics: ix.rootMetrics, nodes: ix.nodes, values: ix.values.freezeForReads(),
		exclusions:         cloner.cloneExclusions(ix.exclusions),
		observedExclusions: cloner.cloneExclusions(ix.observedExclusions),
		localInspectors:    cloneInspectorBindings(ix.localInspectors), readOwner: ix.searchOwner(),
	}
	view.readValues = view.values.searchValues()
	if ix.readOwner == nil {
		ix.readValues = view.readValues
	}
	view.bindDirectEquality()
	return view
}

func cloneInspectorBindings(source [][]*inspectorRuntime) [][]*inspectorRuntime {
	result := slices.Clone(source)
	for n, bindings := range source {
		result[n] = slices.Clone(bindings)
	}
	return result
}
