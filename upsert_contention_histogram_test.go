package ruleix_test

import (
	"math/bits"
	"time"
)

// Logarithmic bins retain all samples with at most 3.125% quantization error.
// Each reader owns its histogram; aggregation occurs only after joining workers.
type contentionHistogram struct {
	bins    [2048]uint64
	count   uint64
	maximum int64
	slow    uint64
}

func (h *contentionHistogram) add(duration time.Duration) {
	ns := max(int64(duration), 1)
	bucket := int(ns)
	if ns >= 64 {
		exponent := bits.Len64(uint64(ns)) - 1
		bucket = (exponent-5)*32 + int(ns>>uint(exponent-5))
	}
	h.bins[bucket]++
	h.count++
	h.maximum = max(h.maximum, ns)
	if ns > int64(20*time.Microsecond) {
		h.slow++
	}
}

func (h *contentionHistogram) merge(other *contentionHistogram) {
	for i, n := range other.bins {
		h.bins[i] += n
	}
	h.count += other.count
	h.maximum = max(h.maximum, other.maximum)
	h.slow += other.slow
}

func (h *contentionHistogram) percentile(percent float64) float64 {
	target := uint64(float64(h.count)*percent + 0.999999)
	var count uint64
	for bucket, n := range h.bins {
		count += n
		if count >= target {
			if bucket < 64 {
				return float64(bucket)
			}
			shift := (bucket-64)/32 + 1
			upper := int64(33+(bucket-64)%32) << uint(shift)
			return float64(upper - 1)
		}
	}
	return 0
}
