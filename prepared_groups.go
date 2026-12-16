package ruleix

import (
	"math"
	"math/bits"

	"github.com/RoaringBitmap/roaring/v2"
)

// Individual bits are internal experiment controls. Only adaptive preparation
// is requested by the public builder. No mode is consulted during a search.
type groupFeatures uint8

const (
	compileGroup groupFeatures = 1 << iota
	decodeGroup
	maskGroup
	projectBounds
	projectHeads
	boundGroup
	boundBlocks
	adaptiveGroup
)

type preparedPlan[T any] struct {
	anchor int
	ops    []wideOperand[T]
	groups map[*equalitySet]*preparedGroup
}

type preparedGroup struct {
	ids     []uint32
	columns []groupColumn
}

// Each slice is a window into one allocation shared by all groups of this
// anchor. Group order is the posting's internal ID order, independent of physical circle order.
type groupColumn struct {
	wild, until []uint64
	pairs       []uint16
	heads       []uint32
	box         *groupBox
	blocks      []groupBox
}

type groupBox struct{ low, high geoVector }

type groupSource interface{ groupSets() []equalitySet }

func (r *eqRule[T, V, K]) groupSets() []equalitySet { return r.values.sets }

type groupProjector interface{ groupData() groupInput }

type groupInput struct {
	wild, until *roaring.Bitmap
	bounds      *betweenSmallBounds
	tree        *geoTree
}

func (r *eqRule[T, V, K]) groupData() groupInput {
	return groupInput{wild: nonemptyWildcard(r.wildcard)}
}
func (r *smallBetweenRule[T, V]) groupData() groupInput {
	return groupInput{wild: nonemptyWildcard(r.from.wildcard), until: nonemptyWildcard(r.until.wildcard), bounds: r.bounds}
}
func (r *geoRule[T]) groupData() groupInput {
	if uint64(len(r.tree.circles)) > uint64(^uint32(0)) || r.tree.post != nil && r.tree.post.features&geoIntern != 0 {
		return groupInput{wild: nonemptyWildcard(r.wildcard)}
	}
	return groupInput{wild: nonemptyWildcard(r.wildcard), tree: &r.tree}
}

// Prefer the most selective exact partition. Dynamic anchor selection may
// still choose a different child at search time. It keeps ordinary execution.
func groupAnchor[T any](r *allRule[T]) (int, []equalitySet) {
	anchor := -1
	var sets []equalitySet
	for mask := r.emptyKeys & r.maskEqualityOrder; mask != 0; mask &= mask - 1 {
		i := bits.TrailingZeros8(mask)
		if source, ok := r.children[i].(groupSource); ok {
			if s := source.groupSets(); len(s) > len(sets) {
				anchor, sets = i, s
			}
		}
	}
	return anchor, sets
}

type groupSize struct{ slots, words, groups int }

func (s *groupSize) add(n int) {
	s.slots += n
	s.words += (n + 63) / 64
	s.groups++
}

func (r *allRule[T]) prepareGroups(features groupFeatures) *preparedPlan[T] {
	return r.prepareFundedGroups(features, false)
}
func (r *allRule[T]) prepareFundedGroups(features groupFeatures, independent bool) *preparedPlan[T] {
	if features == 0 || !r.narrowMaskPrepared || !r.directIDComplete || !r.useWidePosting(0) {
		return nil
	}
	if features == adaptiveGroup && r.geoLimit == 0 {
		return nil
	}
	anchor, sets := groupAnchor(r)
	if anchor < 0 {
		return nil
	}
	var ops [7]wideOperand[T]
	n := wideOperands(r, anchor, &ops)
	if n == 0 {
		return nil
	}
	var inputs [7]groupInput
	possible := compileGroup | decodeGroup
	for i, op := range ops[:n] {
		src, ok := op.(groupProjector)
		if !ok {
			return nil
		}
		in := src.groupData()
		inputs[i] = in
		if in.wild != nil || in.until != nil {
			possible |= maskGroup
		}
		if in.bounds != nil {
			possible |= projectBounds
		}
		if in.tree != nil {
			possible |= projectHeads | boundGroup | boundBlocks
		}
	}
	floor := equalityArrayLimit + 1
	if features == adaptiveGroup {
		floor = 65
	}
	var size groupSize
	for i := range sets {
		k := sets[i].cardinality()
		if k >= uint64(floor) && k <= wideLimit {
			size.add(int(k))
		}
	}
	if size.groups == 0 {
		return nil
	}
	if features == adaptiveGroup {
		features = chooseGroupFeatures(sets, inputs[:n], &size, possible, independent)
	}
	features &= possible
	if features == 0 {
		return nil
	}
	plan := &preparedPlan[T]{anchor: anchor}
	if features&compileGroup != 0 {
		plan.ops = append([]wideOperand[T](nil), ops[:n]...)
	}
	if features&^compileGroup != 0 {
		plan.groups = projectGroups(sets, inputs[:n], features, floor, size)
	}
	return plan
}

func projectGroups(
	sets []equalitySet, inputs []groupInput, f groupFeatures, floor int, size groupSize,
) map[*equalitySet]*preparedGroup {
	result := make(map[*equalitySet]*preparedGroup, size.groups)
	groups := make([]preparedGroup, size.groups)
	var decoded []uint32
	if f&decodeGroup != 0 {
		decoded = make([]uint32, size.slots)
	}
	var columns []groupColumn
	var storage [7]groupStorage
	if f&^(compileGroup|decodeGroup) != 0 {
		columns = make([]groupColumn, size.groups*len(inputs))
		for i, in := range inputs {
			storage[i].allocate(in, size, f)
		}
	}
	var buf [wideLimit]uint32
	var pos groupSize
	for i := range sets {
		if pos.groups == size.groups {
			break
		}
		set := &sets[i]
		k := set.cardinality()
		if k < uint64(floor) || k > wideLimit {
			continue
		}
		group := &groups[pos.groups]
		result[set] = group
		dst := buf[:0]
		if decoded != nil {
			dst = decoded[pos.slots:pos.slots]
		}
		ids := batchPostingIDs(set, dst)
		if decoded != nil {
			group.ids = ids[:len(ids):len(ids)]
		}
		if columns != nil {
			group.columns = columns[:len(inputs):len(inputs)]
			columns = columns[len(inputs):]
			for j, in := range inputs {
				storage[j].fill(&group.columns[j], in, ids, pos)
			}
		}
		pos.add(len(ids))
	}
	return result
}

type groupStorage struct {
	groupColumn
	boxes []groupBox
}

func (s *groupStorage) allocate(in groupInput, size groupSize, f groupFeatures) {
	if f&maskGroup != 0 {
		if in.wild != nil {
			s.wild = make([]uint64, size.words)
		}
		if in.until != nil {
			s.until = make([]uint64, size.words)
		}
	}
	if f&projectBounds != 0 && in.bounds != nil {
		s.pairs = make([]uint16, size.slots)
	}
	if in.tree == nil {
		return
	}
	if f&projectHeads != 0 && uint64(len(in.tree.circles)) <= math.MaxUint32 {
		s.heads = make([]uint32, size.slots)
	}
	if f&boundGroup != 0 {
		s.boxes = make([]groupBox, size.groups)
	}
	if f&boundBlocks != 0 {
		s.blocks = make([]groupBox, size.words)
	}
}

func groupWindow[V any](data []V, start, n int) []V {
	if data == nil {
		return nil
	}
	return data[start : start+n : start+n]
}

func (s *groupStorage) fill(c *groupColumn, in groupInput, ids []uint32, pos groupSize) {
	words := (len(ids) + 63) / 64
	c.wild = groupWindow(s.wild, pos.words, words)
	c.until = groupWindow(s.until, pos.words, words)
	c.pairs = groupWindow(s.pairs, pos.slots, len(ids))
	c.heads = groupWindow(s.heads, pos.slots, len(ids))
	c.blocks = groupWindow(s.blocks, pos.words, words)
	if s.boxes != nil {
		c.box = &s.boxes[pos.groups]
		c.box.reset()
	}
	for i := range c.blocks {
		c.blocks[i].reset()
	}
	for i, id := range ids {
		if c.wild != nil && in.wild.Contains(id) {
			c.wild[i/64] |= 1 << (i % 64)
		}
		if c.until != nil && in.until.Contains(id) {
			c.until[i/64] |= 1 << (i % 64)
		}
		if c.pairs != nil && uint64(id) < uint64(len(in.bounds.keys)) {
			c.pairs[i] = in.bounds.values[in.bounds.keys[id]]
		}
		if in.tree != nil && uint64(id) < uint64(len(in.tree.heads)) {
			c.addGeo(in.tree, i, id)
		}
	}
}

func (c *groupColumn) addGeo(t *geoTree, slot int, id uint32) {
	link := t.heads[id]
	if c.heads != nil {
		c.heads[slot] = link
	}
	if c.box == nil && c.blocks == nil {
		return
	}
	for link != 0 {
		circle := &t.circles[link-1]
		if c.box != nil {
			c.box.expand(circle)
		}
		if c.blocks != nil {
			c.blocks[slot/64].expand(circle)
		}
		link = circle.next
	}
}

func (b *groupBox) reset() { b.low = geoVector{1, 1, 1}; b.high = geoVector{-1, -1, -1} }
func (b *groupBox) expand(c *geoCircle) {
	radius := math.Sqrt(math.Abs(c.chord2))
	if math.Signbit(c.chord2) {
		radius = 2
	}
	for d, v := range c.center {
		b.low[d] = min(b.low[d], v-radius-1e-15)
		b.high[d] = max(b.high[d], v+radius+1e-15)
	}
}
func (b *groupBox) contains(q geoVector) bool {
	for d, v := range q {
		if v < b.low[d] || v > b.high[d] {
			return false
		}
	}
	return true
}
