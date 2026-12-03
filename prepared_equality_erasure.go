package ruleix

// Resolve the keys of tail survivors during source-only preparation. Publishing
// a small deletion must not range over the complete equality key map to find
// those keys. No reverse key dictionary is retained between updates.
func prepareEqualityErasure[K comparable](index *equalityIndex[K], empty map[K]struct{},
	relocated ...func(uint32, uint32),
) func() {
	record := func(from, to uint32) {
		for _, visit := range relocated {
			visit(from, to)
		}
	}
	if len(empty) == 0 {
		return func() {}
	}
	if index.offsets == nil {
		visitInlineErasureMoves(index, empty, record)
		return func() { index.eraseKeys(empty) }
	}
	type move struct {
		key      K
		from, to uint32
	}
	holes := make([]uint32, 0, len(empty))
	for key := range empty {
		if offset, found := index.offsets[key]; found {
			holes = append(holes, offset)
		}
	}
	remaining := uint32(len(index.sets) - len(holes))
	var moves []move
	position := 0
	for key, offset := range index.offsets {
		if _, drop := empty[key]; drop || offset < remaining {
			continue
		}
		for holes[position] >= remaining {
			position++
		}
		moves = append(moves, move{key: key, from: offset, to: holes[position]})
		record(offset, holes[position])
		position++
	}
	return func() {
		for key := range empty {
			delete(index.offsets, key)
		}
		for _, relocation := range moves {
			index.storeSet(relocation.to, index.sets[relocation.from])
			index.offsets[relocation.key] = relocation.to
		}
		clear(index.sets[remaining:])
		index.sets = index.sets[:remaining]
		index.trimBitmapOffsets(remaining)
		if int(remaining) <= len(index.keys) {
			clear(index.keys[:])
			for key, offset := range index.offsets {
				index.keys[offset] = key
			}
			index.count = uint8(remaining)
			index.offsets = nil
			index.hint = 0
		}
	}
}

func visitInlineErasureMoves[K comparable](index *equalityIndex[K], empty map[K]struct{}, visit func(uint32, uint32)) {
	var next uint32
	for offset := range int(index.count) {
		if _, drop := empty[index.keys[offset]]; !drop {
			if uint32(offset) != next {
				visit(uint32(offset), next)
			}
			next++
		}
	}
}
