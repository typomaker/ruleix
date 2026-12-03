package ruleix

import "github.com/RoaringBitmap/roaring/v2"

// buildOptions is intentionally internal. It lets correctness and benchmark
// fixtures compare the one-pass streaming policy with exact-first planning
// without expanding the public build contract.
type buildOptions struct {
	compilePhysicalAliases bool
	compileStrictAntonyms  bool
	enableStreaming        bool
	// identityLossy selects the exact-key head of every Lossy representation
	// ladder after normal policy analysis. It is a test/benchmark control, not
	// a public memory-limit mode.
	identityLossy            bool
	observeWorkingUsage      func(usage, target uint64)
	disableBetweenCompaction bool
	preparedFingerprints     map[*roaring.Bitmap]bitmapFingerprint
	preparedSources          map[*roaring.Bitmap]bitmapSourceState
	sourceRegistry           *bitmapSourceRegistry
	bitmapPreparation        **bitmapSearchPreparation
}
