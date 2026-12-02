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
