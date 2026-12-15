package ruleix

// Large rebuilds can exhaust a short-list bin in bursts. Allocate overflow
// only for capacities that actually fill. Each entry holds one typed pointer
// because all buffers in a bin have the same capacity.
type rebuildBins [5][]*uint32

const rebuildBinLimit = 2048

func (b *rebuildBins) push(slot int, ptr *uint32) {
	bin := b[slot]
	if len(bin) == rebuildBinLimit {
		return
	}
	if bin == nil {
		bin = make([]*uint32, 0, rebuildBinLimit)
	}
	b[slot] = append(bin, ptr)
}

func (b *rebuildBins) pop(slot int) *uint32 {
	bin := b[slot]
	if len(bin) == 0 {
		return nil
	}
	last := len(bin) - 1
	ptr := bin[last]
	bin[last] = nil
	b[slot] = bin[:last]
	return ptr
}
