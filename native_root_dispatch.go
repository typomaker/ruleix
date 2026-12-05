package ruleix

const (
	nativeDirectRootFlag uint8 = 1 << iota
	nativeBatchBitmapFlag
	nativeDirectAllRootFlag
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
	if _, ok := unwrapExecutionRule(ix.root).(nativeBatchBitmapSource[C]); ok {
		ix.nativeRootFlags |= nativeBatchBitmapFlag
	}
}

func (ix *Index[C, ID]) nativeExecutionRoot() Rule[C] {
	if ix.nativeRootFlags&nativeDirectRootFlag != 0 {
		return ix.root
	}
	return unwrapExecutionRule(ix.root)
}
