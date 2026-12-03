package ruleix

// TestOnlyReadPlan measures the unchanged read-only planner without applying it.
// Benchmarks call it serially; it is not part of the production package API.
func (ix *Index[C, ID]) TestOnlyReadPlan(ids []ID, values [][]C) (
	map[ID]*pendingID[C, ID], uint64, *indexMutation[C], error,
) {
	return ix.planUpsert(ids, values)
}
