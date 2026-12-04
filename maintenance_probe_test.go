package ruleix

// Benchmark setup equivalent to an unchanged Upsert of every surviving slot.
// Direct marking excludes input validation and temporary pending-ID maps from
// the separately timed Sync operation. It changes no posting or ID value.
func (ix *Index[C, ID]) TestPrepareSyncRetiringPrefix(retired uint64) {
	ix.writers.Lock()
	defer ix.writers.Unlock()
	ix.mu.Lock()
	defer ix.mu.Unlock()
	ix.touched.Clear()
	ix.touched.Or(ix.live)
	ix.touched.RemoveRange(0, retired)
}

type TestPostingPrecision struct {
	Node uint32
	Part uint8
}

func (ix *Index[C, ID]) TestPostingPrecisions() map[TestPostingPrecision]uint32 {
	ix.mu.RLock()
	defer ix.mu.RUnlock()
	out := make(map[TestPostingPrecision]uint32, len(ix.postingOwners))
	for key, owner := range ix.postingOwners {
		out[TestPostingPrecision{uint32(key.node), key.part}] = owner.precision
	}
	return out
}
