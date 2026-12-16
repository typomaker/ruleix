package ruleix

func reserveAt(expected int) int { return max(256, expected/32) }

func resizeBuffer[T any](s []T, capacity int) []T {
	out := make([]T, len(s), capacity)
	copy(out, s)
	return out
}

func trimExcess[T any](s []T) []T {
	if cap(s)-len(s) > max(512, len(s)/4) {
		return resizeBuffer(s, len(s))
	}
	return s
}

func sizedEquality[V comparable](h *buildStatistics, id nodeID) equalityIndex[V] {
	n := h.equalitySize(id)
	// A row estimate is only an upper bound on distinct keys.
	if n > 65536 || n > 256 && h.expected > 0 && h.forecast == 0 {
		return equalityIndex[V]{hint: -n}
	}
	return newEqualityIndex[V](n)
}

func (i *equalityIndex[V]) reserveSets(n int) {
	i.hint = n
	i.sets = resizeBuffer(i.sets, n)
	if i.offsets != nil {
		offsets := make(map[V]uint32, n)
		for key, v := range i.offsets {
			offsets[key] = v
		}
		i.offsets = offsets
	}
}

func (i *equalityIndex[V]) finishSizing() {
	// An unfinished sample still owns its intermediate map and slice.
	if i.hint < 0 {
		i.hint = cap(i.sets)
	}
	if i.hint-len(i.sets) > max(512, len(i.sets)/4) {
		i.reserveSets(len(i.sets))
	}
}

// Full chunks keep their storage until the single copy before compilation.
// The runtime sees a contiguous slice and never follows chunk pointers.
type circleBuffer struct {
	tree            *geoTree
	next            *circleBuffer
	blocks          [][]geoCircle
	total, expected int
}

func (b *circleBuffer) grow() {
	cs := b.tree.circles
	if b.expected > len(cs) && (b.expected <= 4096 || len(cs) >= max(256, b.expected/64)) {
		b.tree.circles = resizeBuffer(cs, b.expected)
		b.expected = 0
		return
	}
	if len(cs) < 4096 || b.expected > len(cs) {
		return
	}
	b.blocks = append(b.blocks, cs)
	b.total += len(cs)
	b.tree.circles = make([]geoCircle, 0, min(32768, b.total))
}

func (ids *nodeIDAllocator) finishCircles() {
	for ids.circles != nil {
		b := ids.circles
		ids.circles = b.next
		cs := b.tree.circles
		if len(b.blocks) > 0 {
			out := make([]geoCircle, 0, b.total+len(cs))
			for _, chunk := range b.blocks {
				out = append(out, chunk...)
			}
			b.tree.circles = append(out, cs...)
		} else {
			b.tree.circles = trimExcess(cs)
		}
		*b = circleBuffer{}
	}
}

func (i *equalityIndex[V]) maybeReserve(buffers *equalityBuildBuffers) {
	if i.hint >= 0 {
		return
	}
	expected := -i.hint
	at := reserveAt(expected)
	if buffers != nil && buffers.sampleRows < 0 {
		// A measured distinct count warrants a smaller confirmation sample.
		// Reserve the sample once to avoid growing both containers repeatedly.
		at = max(256, expected/128)
		if len(i.sets) == 256 && at > 256 {
			i.reserveSets(at)
			i.hint = -expected
			return
		}
	}
	if len(i.sets) == at {
		// A cold count estimates rows, not distinct keys. Repeated keys
		// or wildcards in the prefix make that upper bound unreliable.
		if buffers != nil && buffers.sampleRows > len(i.sets)+len(i.sets)/16 {
			i.hint = 0
			return
		}
		i.reserveSets(expected)
	}
}
