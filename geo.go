package ruleix

import (
	"fmt"
	"math"

	"github.com/RoaringBitmap/roaring/v2"
)

// WithinRadiusBy matches query points inside or on stored circles on a sphere
// of mean radius 6371008.8 m. Only Build reads radiusMeters. Missing stored
// points match every query. Missing or invalid queries match only wildcards.
func WithinRadiusBy[T any](point Getter[T, GeoPoint], radiusMeters Getter[T, float64]) Rule[T] {
	return &geoRule[T]{point: point, input: &geoInput[T]{radius: radiusMeters}}
}

// Both the radius getter and chunk storage are input-only. Release the
// getter too, including any data captured by its closure.
type geoInput[T any] struct {
	radius Getter[T, float64]
	buffer *circleBuffer
}

type geoRule[T any] struct {
	nodeID   nodeID
	input    *geoInput[T]
	point    Getter[T, GeoPoint]
	wildcard *roaring.Bitmap
	tree     geoTree
}

func (r *geoRule[T]) runtimeNodeID() nodeID    { return r.nodeID }
func (*geoRule[T]) inspectionStrategy() string { return "geo-radius" }
func (*geoRule[T]) rule()                      {}
func (r *geoRule[T]) newState(ids *nodeIDAllocator, hints *buildStatistics) Rule[T] {
	id := ids.allocate()
	state := &geoRule[T]{nodeID: id, point: r.point, input: &geoInput[T]{radius: r.input.radius}, wildcard: roaring.New()}
	state.input.buffer = &circleBuffer{tree: &state.tree, next: ids.circles,
		expected: hints.estimate(int(hints.node(id).circles))}
	ids.circles = state.input.buffer
	return state
}
func (r *geoRule[T]) collectBuildStatistics(stats []nodeBuildStatistics) {
	stats[r.nodeID].circles = saturatedCount(len(r.tree.circles))
}
func (*geoRule[T]) exclude(T, *roaring.Bitmap, *bitmapPool) {}
func (r *geoRule[T]) prepareSearch() {
	r.input = nil
	r.tree.prepare()
}

func (r *geoRule[T]) validate(v T) error {
	p, ok := r.point(v)
	if !ok {
		return nil
	}
	if !p.valid() {
		return fmt.Errorf("ruleix: WithinRadiusBy requires latitude in [-90,90] and longitude in [-180,180]")
	}
	radius, ok := r.input.radius(v)
	if !ok || radius < 0 || math.IsNaN(radius) || math.IsInf(radius, 1) {
		return fmt.Errorf("ruleix: WithinRadiusBy requires a finite nonnegative radius in meters")
	}
	return nil
}

func (r *geoRule[T]) insert(v T, id uint32) {
	p, ok := r.point(v)
	if !ok {
		r.wildcard.Add(id)
		return
	}
	radius, _ := r.input.radius(v)
	if len(r.tree.circles) == cap(r.tree.circles) && r.input.buffer != nil {
		r.input.buffer.grow()
	}
	r.tree.circles = append(r.tree.circles, newGeoCircle(p, radius, id))
}

func (r *geoRule[T]) cardinality(v T, _ *bitmapPool) uint64 { return r.estimateCardinality(v) }
func (r *geoRule[T]) estimateCardinality(v T) uint64 {
	n := r.wildcard.GetCardinality()
	p, ok := r.point(v)
	if !ok || !p.valid() {
		return n
	}
	if r.tree.box != nil && !r.tree.box.contains(p.vector()) {
		return n
	}
	if p := r.tree.post; p != nil && p.features&geoIntern != 0 {
		return n + uint64(len(p.shapes.ids))
	}
	return n + uint64(len(r.tree.circles))
}

func (r *geoRule[T]) search(v T, dst *roaring.Bitmap, _ *bitmapPool) {
	dst.Or(r.wildcard)
	if p, ok := r.point(v); ok && p.valid() {
		r.tree.search(p.vector(), dst)
	}
}

// All switches to this lookup when earlier operands leave few candidates.
func (r *geoRule[T]) matchesID(v T, id uint32) bool {
	if r.wildcard.Contains(id) {
		return true
	}
	p, ok := r.point(v)
	return ok && p.valid() && r.tree.matches(p.vector(), id)
}
