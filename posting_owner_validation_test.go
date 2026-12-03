package ruleix

import "testing"

func checkMutablePostingDirectories[C any, ID comparable](t *testing.T, ix *Index[C, ID]) {
	t.Helper()
	_ = visitPostingOwners(ix.writeRoot, func(rule Rule[C]) error {
		if owner, ok := rule.(interface {
			testPostingDirectories(*testing.T, map[postingOwnerKey]*postingComponent)
		}); ok {
			owner.testPostingDirectories(t, ix.postingOwners)
		}
		return nil
	})
}

func (r *eqRule[T, V, K]) testPostingDirectories(t *testing.T, owners map[postingOwnerKey]*postingComponent) {
	checkEqualityHandles(t, &r.values, owners[postingOwnerKey{node: r.nodeID}])
}
func (r *notRule[T, V]) testPostingDirectories(t *testing.T, owners map[postingOwnerKey]*postingComponent) {
	checkEqualityHandles(t, &r.values, owners[postingOwnerKey{node: r.nodeID}])
}
func (r *orderedRule[T, V]) testPostingDirectories(t *testing.T, owners map[postingOwnerKey]*postingComponent) {
	checkOrderedHandles(t, &r.index, owners[postingOwnerKey{node: r.nodeID}])
}
func (r *betweenRule[T, V]) testPostingDirectories(t *testing.T, owners map[postingOwnerKey]*postingComponent) {
	checkOrderedHandles(t, &r.from.index, owners[postingOwnerKey{node: r.nodeID}])
	checkOrderedHandles(t, &r.until.index, owners[postingOwnerKey{node: r.nodeID, part: 1}])
}
func (r *compareByRule[T, V]) testPostingDirectories(t *testing.T, owners map[postingOwnerKey]*postingComponent) {
	for op, index := range r.indexes {
		checkOrderedHandles(t, index, owners[postingOwnerKey{node: r.nodeID, part: uint8(op)}])
	}
}
