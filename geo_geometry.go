package ruleix

import (
	"math"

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
	next   uint32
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

type geoDirectory interface {
	groupBudget() int64
}
type geoNode struct{ low, high geoVector }

func (n *geoNode) contains(q geoVector) bool {
	for i, v := range q {
		if v < n.low[i] || v > n.high[i] {
			return false
		}
	}
	return true
}

type geoTree struct {
	cover   geoDirectory
	post    *geoPostings
	grid    *geoGrid
	circles []geoCircle
	box     *geoNode
	wide    *wideCircleLinks
	heads   []uint32 // One-based links preserve every circle of a repeated ID.
}

func (t *geoTree) prepare() {
	if len(t.circles) == 0 || t.heads != nil {
		return
	}
	if t.post != nil && t.post.features&geoIntern != 0 {
		t.heads = []uint32{}
		return
	}
	var last uint32
	for i := range t.circles {
		last = max(last, t.circles[i].id)
	}
	if uint64(len(t.circles)) > math.MaxUint32 {
		t.wide = makeWideLinks(t.circles, int(last)+1)
		t.heads = []uint32{}
		return
	}
	t.heads = make([]uint32, int(last)+1)
	for i := range t.circles {
		c := &t.circles[i]
		c.next = t.heads[c.id]
		t.heads[c.id] = uint32(i + 1)
	}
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
	if t.cover != nil {
		t.queryCover(q, geoOutput{bitmap: dst})
		return
	}
	if t.box == nil || t.box.contains(q) {
		scanCircles(t.circles, q, dst)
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
		if t.wide != nil {
			return t.wide.matches(t.circles, q, id)
		}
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

// Keep the caller's bit set on the stack. A dynamic method taking geoOutput
// would make even unrelated point batches escape to the heap.
func (t *geoTree) queryCover(q geoVector, out geoOutput) {
	if c, ok := t.cover.(*geoCover); ok {
		c.query(t, q, out)
		return
	}
	// Comparison indexes expose contiguous runs without retaining the output.
	runs := t.cover.(interface {
		next(geoVector, int) (int, int, int)
	})
	for i := 0; i >= 0; {
		start, end, next := runs.next(q, i)
		if t.post == nil || out.bitmap != nil && t.post.features&geoIntern == 0 {
			scanCircles(t.circles[start:end], q, out.bitmap)
		} else {
			for j := start; j < end; j++ {
				t.expandCircle(uint32(j), q, out)
			}
		}
		i = next
	}
}

// Repeated IDs can produce more than 2^32-1 circles. Keep native-width
// links out of the hot array without falling back to a scan for those IDs.
type wideCircleLinks struct{ heads, next []int }

func makeWideLinks(cs []geoCircle, count int) *wideCircleLinks {
	w := &wideCircleLinks{heads: make([]int, count), next: make([]int, len(cs))}
	for j := range cs {
		id := cs[j].id
		w.next[j] = w.heads[id]
		w.heads[id] = j + 1
	}
	return w
}
func (w *wideCircleLinks) matches(cs []geoCircle, q geoVector, id uint32) bool {
	if uint64(id) >= uint64(len(w.heads)) {
		return false
	}
	for k := w.heads[id]; k != 0; k = w.next[k-1] {
		if cs[k-1].contains(q) {
			return true
		}
	}
	return false
}
