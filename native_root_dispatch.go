package ruleix

const (
	nativeDirectRootFlag uint8 = 1 << iota
	nativePreparedBatchFlag
	nativeDirectAllRootFlag
	nativeCapturedQueryFlag
)

// Native execution publishes an immutable root. Cache only its dispatch facts,
// not a second interface value; the byte fits the existing Index mode padding.
func (ix *Index[C, ID]) prepareNativeRootDispatch() {
	ix.nativeRootFlags = 0
	switch ix.root.(type) {
	case *allRule[C]:
		ix.nativeRootFlags = nativeDirectRootFlag | nativeDirectAllRootFlag
	case *inspectedRuntimeRule[C], *inspectionDetailsRule[C], *lossyRule[C]:
	default:
		ix.nativeRootFlags = nativeDirectRootFlag
	}
	root := unwrapExecutionRule(ix.root)
	if _, ok := root.(nativePreparedBatchSource[C]); ok {
		ix.nativeRootFlags |= nativePreparedBatchFlag
	}
	if source, ok := root.(nativeCapturedQuerySource[C]); ok && source.supportsCapturedNativeQuery() {
		ix.nativeRootFlags |= nativeCapturedQueryFlag
	}
}

func (ix *Index[C, ID]) nativeExecutionRoot() Rule[C] {
	if ix.nativeRootFlags&nativeDirectRootFlag != 0 {
		return ix.root
	}
	return unwrapExecutionRule(ix.root)
}
