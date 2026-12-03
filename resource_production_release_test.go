package ruleix_test

import (
	"os"
	"runtime"
	"slices"
)

// Optional fixture control keeps the patch rows and probe ID, then releases the
// original pointer-rich input before measuring updates. Default runs preserve
// historical input retention. Assign caller cells before GC, not after return.
func releaseResourceProductionInput(rows *[]productionBenchmarkConstraint, ids *[]productionBenchmarkID) {
	if os.Getenv("RULEIX_RESOURCE_RELEASE_INPUT") != "1" {
		return
	}
	patchRows := slices.Clone((*rows)[:256])
	patchIDs := append(slices.Clone((*ids)[:256]), (*ids)[len(*ids)-1])
	*rows, *ids = patchRows, patchIDs
	runtime.GC()
	runtime.GC()
}
