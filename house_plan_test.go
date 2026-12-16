package ruleix

// HousePlanForTest inspects the actual compiled plan without instrumentation
// in timed searches. The anchor count is a per-offer estimate before reuse.
func HousePlanForTest[T any, ID comparable](ix *Index[T, ID], q []T) (string, int) {
	root := ix.root.(*allRule[T])
	kind := "none"
	for _, child := range root.children {
		geo, ok := child.(*geoRule[T])
		if !ok {
			continue
		}
		switch {
		case geo.tree.post != nil && geo.tree.post.features&geoExactCells != 0:
			kind = "Exact"
		case geo.tree.grid != nil && geo.tree.grid.keys != nil:
			kind = "sparse"
		case geo.tree.grid != nil:
			kind = "dense"
		case geo.tree.cover != nil:
			kind = coverName(&geo.tree)
		default:
			kind = "scan"
		}
	}
	total := 0
	for _, v := range q {
		if i, _, card := batchAnchor(root, v, nil); i >= 0 {
			total += int(card)
		}
	}
	return kind, total
}
