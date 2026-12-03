package ruleix

// Nonempty Roaring postings have at most 2^32 members. Encoding cardinality-1
// leaves room for readiness in the same 16-byte value as bitmapFingerprint.
// Content validity and copy-on-write readiness are independent properties.
type bitmapSourceState struct {
	checksum            uint64
	cardinalityMinusOne uint32
	prepared            bool
}

func newBitmapSourceState(fingerprint bitmapFingerprint, prepared bool) bitmapSourceState {
	return bitmapSourceState{checksum: fingerprint.checksum,
		cardinalityMinusOne: uint32(fingerprint.cardinality - 1), prepared: prepared}
}

func (s bitmapSourceState) fingerprint() bitmapFingerprint {
	return bitmapFingerprint{checksum: s.checksum, cardinality: uint64(s.cardinalityMinusOne) + 1}
}
