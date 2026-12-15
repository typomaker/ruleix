package ruleix

import (
	"os"
	"testing"
)

var profileIndex *Index[wideRow, int]

// M1 Max, Go 1.27.3, GOMAXPROCS=1 GOGC=100, EBG mixed Base vs H.
// Search 1,466,975 -> 266,931 ns. Build 13.58 -> 17.00 ms with profiles.
// Focused allocation, live heap and CPU profiles. Run one variant per
// process with RULEIX_PREPARED_MODE and -benchtime=500ms -benchmem.
func BenchmarkPreparedFocus(b *testing.B) {
	shape, layout := os.Getenv("RULEIX_WIDE_SHAPE"), os.Getenv("RULEIX_LAYOUT")
	if shape == "" {
		shape = "EBG"
		layout = "mixed"
	}
	var f groupFeatures
	for _, mode := range groupTrials {
		if mode.name == os.Getenv("RULEIX_PREPARED_MODE") {
			f = mode.f
		}
	}
	entries, schema := preparedEntries(16384, layout), preparedSchema(shape, layout)
	b.Run("Build", func(b *testing.B) {
		for b.Loop() {
			profileIndex = trialIndex(b, schema, entries, f)
		}
	})
	b.Run("Search", func(b *testing.B) {
		profileIndex = trialIndex(b, schema, entries, f)
		bank := preparedBank(16384)
		dst := make([][]int, 100)
		for i := range dst {
			dst[i] = make([]int, 0, 512)
		}
		j := 0
		for b.Loop() {
			preparedSearch(profileIndex, bank[j%len(bank)], dst)
			j++
		}
	})
}
