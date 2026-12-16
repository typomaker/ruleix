package ruleix

import (
	"cmp"
	"math"
	"slices"

	"github.com/RoaringBitmap/roaring/v2"
)

// GeoPoint holds latitude and longitude in degrees.
type GeoPoint struct{ Lat, Lon float64 }

const earthRadiusMeters = 6371008.8
const geoLeafSize = 12

type geoVector [3]float64

func (p GeoPoint) valid() bool {
	return p.Lat >= -90 && p.Lat <= 90 && p.Lon >= -180 && p.Lon <= 180
}

func (p GeoPoint) vector() geoVector {
	if math.Abs(p.Lat) == 90 {
		return geoVector{0, 0, math.Copysign(1, p.Lat)}
	}
	if p.Lon == -180 {
		p.Lon = 180
	}
	s, c := math.Sincos(p.Lat * (math.Pi / 180))
	t, u := math.Sincos(p.Lon * (math.Pi / 180))
	return geoVector{c * u, c * t, s}
}

type geoCircle struct {
	center geoVector
	chord2 float64
	id     uint32
	next   int
}

func newGeoCircle(p GeoPoint, meters float64, id uint32) geoCircle {
	// Allow for rounding in both unit vectors at an inclusive boundary.
	// Keep zero exact, including an input of negative zero.
	if meters == 0 {
		return geoCircle{center: p.vector(), id: id}
	}
	angle := min(meters/earthRadiusMeters+1e-15, math.Pi)
	chord := 2 * math.Sin(angle/2)
	// For large caps compare against the antipode. Squared chords near 4
	// lose precision and can include points well outside the requested cap.
	if angle > math.Pi/2 {
		chord = 2 * math.Sin((math.Pi-angle)/2)
		chord = -chord
	}
	return geoCircle{center: p.vector(), chord2: math.Copysign(chord*chord, chord), id: id}
}

func (c *geoCircle) contains(q geoVector) bool {
	x, y, z := c.center[0], c.center[1], c.center[2]
	if math.Signbit(c.chord2) {
		x += q[0]
		y += q[1]
		z += q[2]
		return x*x+y*y+z*z >= -c.chord2
	}
	x -= q[0]
	y -= q[1]
	z -= q[2]
	return x*x+y*y+z*z <= c.chord2
}

// Nodes are in preorder. skip points past the entire subtree, so a query
// needs neither a traversal stack nor pointers between nodes.
type geoNode struct {
	low, high        geoVector
	start, end, skip int
}

func (n *geoNode) contains(q geoVector) bool {
	for i, v := range q {
		if v < n.low[i] || v > n.high[i] {
			return false
		}
	}
	return true
}

type geoTree struct {
	post    *geoPostings
	grid    *geoGrid
	circles []geoCircle
	nodes   []geoNode
	heads   []int // One-based links preserve every circle of a repeated ID.
}

func (t *geoTree) prepare() {
	if len(t.circles) == 0 || t.heads != nil {
		return
	}
	if t.post != nil && t.post.features&geoIntern != 0 {
		t.post.prepareShared(t)
		t.heads = []int{}
		return
	}
	if t.grid == nil && (t.post == nil || t.post.features&geoExactCells == 0) && len(t.circles) > geoLeafSize {
		t.build(0, len(t.circles))
	}
	var last uint32
	for i := range t.circles {
		last = max(last, t.circles[i].id)
	}
	t.heads = make([]int, int(last)+1)
	for i := range t.circles {
		c := &t.circles[i]
		c.next = t.heads[c.id]
		t.heads[c.id] = i + 1
	}
}

func (t *geoTree) build(start, end int) {
	idx := len(t.nodes)
	n := geoNode{low: geoVector{1, 1, 1}, high: geoVector{-1, -1, -1}}
	entries := t.circles[start:end]
	lo, hi := entries[0].center, entries[0].center
	for i := range entries {
		c := &entries[i]
		radius := math.Sqrt(math.Abs(c.chord2))
		if math.Signbit(c.chord2) {
			radius = 2
		}
		// Round the enclosing box outwards so pruning cannot drop a tangent hit.
		for d, v := range c.center {
			lo[d] = min(lo[d], v)
			hi[d] = max(hi[d], v)
			n.low[d] = min(n.low[d], v-radius-1e-15)
			n.high[d] = max(n.high[d], v+radius+1e-15)
		}
	}
	t.nodes = append(t.nodes, n)
	if len(entries) <= geoLeafSize {
		n.start, n.end = start, end
	} else {
		axis := 0
		for d := range lo {
			if hi[d]-lo[d] > hi[axis]-lo[axis] {
				axis = d
			}
		}
		slices.SortFunc(entries, func(a, b geoCircle) int { return cmp.Compare(a.center[axis], b.center[axis]) })
		mid := start + len(entries)/2
		t.build(start, mid)
		t.build(mid, end)
	}
	n.skip = len(t.nodes)
	t.nodes[idx] = n
}

func (t *geoTree) search(q geoVector, dst *roaring.Bitmap) {
	if t.post != nil && t.post.features&(geoExactCells|geoIntern) != 0 {
		t.collect(q, geoOutput{bitmap: dst})
		return
	}
	if t.grid != nil {
		t.grid.search(t, q, dst)
		return
	}
	if len(t.nodes) == 0 {
		scanCircles(t.circles, q, dst)
		return
	}
	for i := 0; i < len(t.nodes); {
		n := &t.nodes[i]
		if !n.contains(q) {
			i = n.skip
			continue
		}
		if n.end != 0 {
			scanCircles(t.circles[n.start:n.end], q, dst)
		}
		i++
	}
}

func scanCircles(entries []geoCircle, q geoVector, dst *roaring.Bitmap) {
	for i := range entries {
		if entries[i].contains(q) {
			dst.Add(entries[i].id)
		}
	}
}

func (t *geoTree) matches(q geoVector, id uint32) bool {
	if t.post != nil && t.post.features&geoIntern != 0 {
		if uint64(id)+1 >= uint64(len(t.post.shapes.start)) {
			return false
		}
		for _, k := range t.post.shapes.links(id) {
			if t.circles[k].contains(q) {
				return true
			}
		}
		return false
	}
	if uint64(id) >= uint64(len(t.heads)) {
		return false
	}
	for link := t.heads[id]; link != 0; {
		c := &t.circles[link-1]
		if c.contains(q) {
			return true
		}
		link = c.next
	}
	return false
}
