package ruleix

import "github.com/RoaringBitmap/roaring/v2"

func replaceMutableUniverse[C any](rule Rule[C], universe *roaring.Bitmap) Rule[C] {
	switch r := rule.(type) {
	case *matchAllRule[C]:
		return newMatchAllRule[C](universe)
	case *allRule[C]:
		for i, child := range r.children {
			r.children[i] = replaceMutableUniverse(child, universe)
		}
	case *inspectedRuntimeRule[C]:
		r.child = replaceMutableUniverse(r.child, universe)
	}
	return rule
}

func hasMutableInspector[C any](rule Rule[C]) bool {
	switch r := rule.(type) {
	case *inspectRule[C]:
		return true
	case *allRule[C]:
		for _, child := range r.children {
			if hasMutableInspector(child) {
				return true
			}
		}
	case *inspectionDetailsRule[C]:
		return hasMutableInspector(r.child)
	case *streamingAdaptiveLeaf[C]:
		return hasMutableInspector(r.child)
	}
	return false
}

// Compiled policy wrappers still constrain which search optimizations are
// eligible, even after the original Lossy decorators have been removed.
func hasMutableMemoryLimit[C any](rule Rule[C]) bool {
	switch r := rule.(type) {
	case *inspectionDetailsRule[C]:
		return r.details.MemoryLimitAvailable || hasMutableMemoryLimit(r.child)
	case *allRule[C]:
		for _, child := range r.children {
			if hasMutableMemoryLimit(child) {
				return true
			}
		}
	case *inspectRule[C]:
		return hasMutableMemoryLimit(r.child)
	case *streamingAdaptiveLeaf[C]:
		return hasMutableMemoryLimit(r.child)
	}
	return false
}

func hasExclusionOperand[C any](rule Rule[C]) bool {
	switch r := rule.(type) {
	case *allRule[C]:
		for _, child := range r.children {
			if hasExclusionOperand(child) {
				return true
			}
		}
	case *inspectedRuntimeRule[C]:
		return hasExclusionOperand(r.child)
	default:
		_, ok := rule.(exclusionRule[C])
		return ok
	}
	return false
}
