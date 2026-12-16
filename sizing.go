package ruleix

import (
	"fmt"
	"math/bits"
)

// BuilderOption configures one incremental build.
type BuilderOption interface{ applyBuilder(*buildOptions) error }

type sizeHint int

// WithSizeHint tells the builder how many calls to Add to expect, including
// wildcards and repeated IDs. The hint does not limit the number of constraints.
// Zero uses the schema forecast. A negative hint causes a setup error.
// If all hints are valid, the last one wins.
func WithSizeHint(n int) BuilderOption { return sizeHint(n) }

func (n sizeHint) applyBuilder(o *buildOptions) error {
	if n < 0 {
		return fmt.Errorf("ruleix: negative size hint: %d", n)
	}
	o.expected = int(n)
	return nil
}

// Keep forecasts separate from both the last observed row count (used by
// inspection) and any caller-supplied size. Never scale the schema in place.
func (s *buildStatistics) forRows(rows int) buildStatistics {
	if s == nil {
		return buildStatistics{expected: rows}
	}
	h := *s
	h.expected = rows
	return h
}

// Grow immediately. After a decrease discard a fifth of the difference,
// rounding up so even a one-element excess eventually disappears.
func smoothCount(old, actual int) int {
	if actual >= old {
		return actual
	}
	delta := old - actual
	return old - delta/5 - min(1, delta%5)
}

func (s *buildStatistics) update(last *buildStatistics) {
	s.forecast = smoothCount(last.forecast, s.entries)
	s.uniqueIDs = smoothCount(last.uniqueIDs, s.uniqueIDs)
	for i := range min(len(last.nodes), len(s.nodes)) {
		n, p := &s.nodes[i], last.nodes[i]
		n.circles = uint32(smoothCount(int(p.circles), int(n.circles)))
		n.equalityValues = uint32(smoothCount(int(p.equalityValues), int(n.equalityValues)))
		n.ordered.smooth(p.ordered)
		for j := range n.between {
			n.between[j].smooth(p.between[j])
		}
		for j := range n.compareBy {
			n.compareBy[j].smooth(p.compareBy[j])
		}
	}
}

func (n *orderedBuildStatistics) smooth(p orderedBuildStatistics) {
	n.uniqueValues = smoothCount(p.uniqueValues, n.uniqueValues)
	n.blocks = smoothCount(p.blocks, n.blocks)
}

const maxReservation = 1 << 24

func (s *buildStatistics) estimate(previous int) int {
	if s == nil {
		return 0
	}
	if s.expected == 0 {
		return min(maxReservation, previous)
	}
	rows := min(maxReservation, s.expected)
	if s.forecast == 0 {
		return rows
	}
	if previous == 0 {
		return 0
	}
	if previous >= s.forecast {
		return rows
	}
	hi, lo := bits.Mul64(uint64(previous), uint64(rows))
	q, _ := bits.Div64(hi, lo, uint64(s.forecast))
	return max(1, int(q))
}

func (s *buildStatistics) idCapacity() int {
	if s == nil {
		return 0
	}
	if s.expected != 0 {
		return s.estimate(s.uniqueIDs)
	}
	return min(maxReservation, capacityHint(s.uniqueIDs))
}

func (s *buildStatistics) equalitySize(id nodeID) int {
	n := s.node(id)
	if s == nil || s.expected == 0 {
		return min(maxReservation, n.equalityCapacity())
	}
	count := int(n.equalityValues)
	if s.forecast > 0 && count < s.forecast/16 {
		return min(s.expected, capacityHint(count), maxReservation)
	}
	return s.estimate(count)
}

func (s *buildStatistics) orderSize(n orderedBuildStatistics, operators int) orderedBuildStatistics {
	if s == nil || s.expected == 0 {
		n.blocks = min(n.blocks, 1024)
		return n
	}
	if s.forecast == 0 {
		size := s.expected / operators
		return orderedBuildStatistics{uniqueValues: min(orderedBlockSize*2, size), blocks: min(8, size/orderedBlockSize)}
	}
	n.uniqueValues = s.estimate(n.uniqueValues)
	n.blocks = min(1024, s.estimate(n.blocks), n.uniqueValues/orderedBlockSize+1)
	return n
}

func (s *buildStatistics) operatorSizes(id nodeID) [5]orderedBuildStatistics {
	a := s.node(id).compareBy
	for j := range a {
		a[j] = s.orderSize(a[j], len(a))
	}
	return a
}
