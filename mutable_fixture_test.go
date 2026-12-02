package ruleix

import (
	"fmt"
	"iter"
)

// buildFixture adapts legacy one-pass test data to the public mutable lifecycle.
// Production callers submit their own bounded, ID-grouped batches.
func buildFixture[C any, ID comparable](b *Builder[C, ID], entries iter.Seq2[C, ID]) (*Index[C, ID], error) {
	if entries == nil {
		return nil, fmt.Errorf("ruleix: nil entry sequence")
	}
	if !mutableFixtureSchema(b.schema) {
		ix, _, err := buildIndex[C, ID](b.schema, entries, true, nil)
		return ix, err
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

// Synthetic executor probes are sealed test-only rules, not public schema nodes.
func mutableFixtureSchema[C any](rule Rule[C]) bool {
	switch r := rule.(type) {
	case *allRule[C]:
		for _, child := range r.children {
			if !mutableFixtureSchema(child) {
				return false
			}
		}
		return true
	case *inspectRule[C]:
		return mutableFixtureSchema(r.child)
	case *lossyRule[C]:
		return mutableFixtureSchema(r.child)
	default:
		_, ok := rule.(interface{ mutate(*indexMutation[C]) })
		return ok
	}
}
