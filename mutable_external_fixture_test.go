package ruleix_test

import (
	"fmt"
	"github.com/typomaker/ruleix"
	"iter"
)

// buildFixture adapts legacy one-pass test data to the public mutable lifecycle.
// Production callers submit their own bounded, ID-grouped batches.
func buildFixture[C any, ID comparable](
	b *ruleix.Builder[C, ID], entries iter.Seq2[C, ID],
) (*ruleix.Index[C, ID], error) {
	if entries == nil {
		return nil, fmt.Errorf("ruleix: nil entry sequence")
	}
	ix, err := b.Build()
	if err != nil {
		return nil, err
	}
	ix.TestInitKernelPool()
	var ids []ID
	var constraints [][]C
	offsets := make(map[ID]int)
	for value, id := range entries {
		pos, exists := offsets[id]
		if !exists {
			pos = len(ids)
			offsets[id] = pos
			ids = append(ids, id)
			constraints = append(constraints, nil)
		}
		constraints[pos] = append(constraints[pos], value)
	}
	if err := ix.Upsert(ids, constraints); err != nil {
		return nil, err
	}
	if err := ix.Sync(); err != nil {
		return nil, err
	}
	return ix, nil
}

func zipFixture[C any, ID any](constraints []C, ids []ID) iter.Seq2[C, ID] {
	if len(constraints) != len(ids) {
		panic("ruleix: fixture length mismatch")
	}
	return func(yield func(C, ID) bool) {
		for i, c := range constraints {
			if !yield(c, ids[i]) {
				return
			}
		}
	}
}
