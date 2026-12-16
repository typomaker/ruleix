package ruleix

import "unsafe"

// Reclaim private array slack or use the space saved by an Exact directory.
// Include slack for allocator rounding on each replacement. Keep the ordinary
// bitmap for scalar requests, fallback anchors and large groups.
func spareBytes[V any](data []V) int64 {
	var v V
	return max(0, int64(cap(data)-len(data))*int64(unsafe.Sizeof(v))-8192)
}

func trimGroupData[V any](data []V) []V {
	if spareBytes(data) == 0 {
		return data
	}
	exact := make([]V, len(data))
	copy(exact, data)
	return exact
}

func chooseGroupFeatures(
	sets []equalitySet, inputs []groupInput, size *groupSize, possible groupFeatures, independent bool,
) groupFeatures {
	var budget int64
	var tree *geoTree
	for _, in := range inputs {
		if in.tree != nil {
			tree = in.tree
			budget = spareBytes(tree.circles)
			if tree.cover != nil {
				budget += tree.cover.groupBudget()
			} else if p := tree.post; independent && p != nil && p.levels != nil && p.broad && p.features == geoExactCells {
				// Fallback levels leave one quarter of the grid allowance
				// for the equality projections that drive anchored queries.
				budget += max(0, int64(gridBudget(len(tree.circles)))/4-8192)
			} else if independent && tree.box != nil && tree.grid == nil && tree.post == nil {
				// Direct needs only the root bounds. Reserve up to twelve
				// bytes per stored link for immutable All columns.
				budget += max(0, 12*int64(len(tree.circles))-8192)
			}
			break
		}
	}
	if budget == 0 {
		return 0
	}
	// The wildcard mask removes a membership lookup per candidate. Block
	// boxes only take priority when consecutive blocks are spatially distinct.
	boxes := spatialFeatures(tree, sets)
	var selected groupFeatures
	for _, f := range []groupFeatures{
		maskGroup, boxes & boundBlocks, decodeGroup, boxes & boundGroup, projectBounds, projectHeads,
	} {
		if possible&f == 0 || f == boundGroup && selected == 0 {
			continue
		}
		next := selected | compileGroup | f
		if groupBytes(inputs, *size, next) <= budget {
			selected = next
		}
	}
	if selected == 0 {
		// A prefix avoids allocating metadata for every key when the complete
		// projection would exceed the available slack. Require at least half the
		// eligible slots to amortize compaction and unsuccessful lookups.
		partial := preparedPrefix(sets, budget)
		if partial.slots*2 >= size.slots {
			*size = partial
			selected = compileGroup | decodeGroup
		}
	}
	if selected != 0 {
		tree.circles = trimGroupData(tree.circles)
	}
	return selected
}

// Conservative estimate for the plan, pointer map, group descriptors,
// column windows and backing slabs. Reserve extra space for size classes.
func groupBytes(inputs []groupInput, size groupSize, f groupFeatures) int64 {
	groups, slots, words := int64(size.groups), int64(size.slots), int64(size.words)
	bytes := int64(512) + groups*112
	if f&decodeGroup != 0 {
		bytes += 4 * slots
	}
	if f&^(compileGroup|decodeGroup) != 0 {
		bytes += groups * int64(len(inputs)) * int64(unsafe.Sizeof(groupColumn{}))
	}
	for _, in := range inputs {
		if f&maskGroup != 0 {
			if in.wild != nil {
				bytes += 8 * words
			}
			if in.until != nil {
				bytes += 8 * words
			}
		}
		if f&projectBounds != 0 && in.bounds != nil {
			bytes += 2 * slots
		}
		if in.tree == nil {
			continue
		}
		if f&projectHeads != 0 {
			bytes += 4 * slots
		}
		if f&boundGroup != 0 {
			bytes += 48 * groups
		}
		if f&boundBlocks != 0 {
			bytes += 48 * words
		}
	}
	return bytes + bytes/8
}

func (b *groupBox) span() float64 {
	return max(0, b.high[0]-b.low[0], b.high[1]-b.low[1], b.high[2]-b.low[2])
}

// Sample a single posting. This heuristic only controls storage. Every
// published box is computed from all circles of every ID in its window.
func spatialFeatures(tree *geoTree, sets []equalitySet) groupFeatures {
	if tree.box == nil {
		return 0
	}
	root := tree.box
	world := groupBox{root.low, root.high}
	var buf [wideLimit]uint32
	var blocks [wideLimit / 64]groupBox
	for i := range sets {
		k := sets[i].cardinality()
		if k <= 64 || k > wideLimit {
			continue
		}
		ids := batchPostingIDs(&sets[i], buf[:0])
		var storage groupStorage
		storage.boxes = make([]groupBox, 1)
		storage.blocks = blocks[:]
		var c groupColumn
		storage.fill(&c, groupInput{tree: tree}, ids, groupSize{})
		var span float64
		for j := range c.blocks {
			span += c.blocks[j].span()
		}
		if k >= 128 && span*2 < c.box.span()*float64(len(c.blocks)) {
			return boundBlocks
		}
		if c.box.span()*2 < world.span() {
			return boundGroup
		}
		break
	}
	return 0
}

func preparedPrefix(sets []equalitySet, budget int64) groupSize {
	var size groupSize
	for i := range sets {
		k := sets[i].cardinality()
		if k <= 64 || k > wideLimit {
			continue
		}
		next := size
		next.add(int(k))
		if groupBytes(nil, next, decodeGroup) > budget {
			break
		}
		size = next
	}
	return size
}
