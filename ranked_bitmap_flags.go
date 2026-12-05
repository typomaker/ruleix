package ruleix

const (
	rankedOwnedFlag uint8 = 1 << iota
	rankedDeferredFlag
)

// Keep one primitive byte in the original ownership slot. Adding a separate
// bool preserves Sizeof but changes aggregate argument/copy lowering on arm64.
func (r *rankedBitmap) isOwned() bool    { return r.flags&rankedOwnedFlag != 0 }
func (r *rankedBitmap) isDeferred() bool { return r.flags&rankedDeferredFlag != 0 }
