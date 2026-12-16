package ruleix

import "math"

// Classify across four internal mask chunks. Each list preserves input
// order. A bounded window keeps large requests independent of heap size.
const pointWindow = 4 * batchWidth

type pointGroups struct {
	keys              [pointWindow]GeoPoint
	first, last, next [pointWindow]uint16
	table             [2 * pointWindow]uint16
	count             int
	hashed            bool
}

func pointHash(p GeoPoint) uint64 {
	// Equal signed zeros must enter the same probe chain.
	h := math.Float64bits(p.Lat+0)*0x9e3779b97f4a7c15 ^ math.Float64bits(p.Lon+0)
	h = (h ^ (h >> 33)) * 0xff51afd7ed558ccd
	return h ^ (h >> 32)
}

func (g *pointGroups) add(row int, p GeoPoint, share bool) {
	k := g.count
	if share {
		k = g.class(p)
	}
	r := uint16(row + 1)
	if k == g.count {
		g.count++
		g.first[k] = r
		g.keys[k] = p
	} else {
		g.next[g.last[k]-1] = r
	}
	g.last[k] = r
	g.next[row] = 0
}

func (g *pointGroups) class(p GeoPoint) int {
	if g.count < 8 {
		for i, key := range g.keys[:g.count] {
			if key == p {
				return i
			}
		}
		return g.count
	}
	if !g.hashed {
		// Seed the directory on transition to the hashed representation.
		g.hashed = true
		for i, key := range g.keys[:8] {
			g.table[g.slot(key)] = uint16(i + 1)
		}
	}
	slot := g.slot(p)
	if k := g.table[slot]; k != 0 {
		return int(k - 1)
	}
	g.table[slot] = uint16(g.count + 1)
	return g.count
}

func (g *pointGroups) slot(p GeoPoint) int {
	i := int(pointHash(p)) & (len(g.table) - 1)
	for g.table[i] != 0 && g.keys[g.table[i]-1] != p {
		i = (i + 1) & (len(g.table) - 1)
	}
	return i
}
