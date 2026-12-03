package ruleix_test

import (
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/typomaker/ruleix"
)

type resourceProductionReaders struct {
	stop    chan struct{}
	joined  sync.WaitGroup
	invalid atomic.Bool
	stats   [3]contentionHistogram
	started time.Time
}

func startResourceProductionReaders(
	ix *ruleix.Index[productionBenchmarkConstraint, productionBenchmarkID],
	query productionBenchmarkConstraint, expected []productionBenchmarkID,
) *resourceProductionReaders {
	r := &resourceProductionReaders{stop: make(chan struct{})}
	ready := make(chan struct{}, len(r.stats))
	start := make(chan struct{})
	for worker := range r.stats {
		r.joined.Add(1)
		go func(worker int) {
			defer r.joined.Done()
			queries := []productionBenchmarkConstraint{query}
			found := [][]productionBenchmarkID{make([]productionBenchmarkID, 0, len(expected))}
			ready <- struct{}{}
			<-start
			for {
				select {
				case <-r.stop:
					return
				default:
				}
				found[0] = found[0][:0]
				before := time.Now()
				ix.Search(queries, found)
				r.stats[worker].add(time.Since(before))
				if !slices.Equal(found[0], expected) {
					r.invalid.Store(true)
				}
			}
		}(worker)
	}
	for range r.stats {
		<-ready
	}
	r.started = time.Now()
	close(start)
	return r
}

func (r *resourceProductionReaders) finish(b *testing.B) (contentionHistogram, float64) {
	close(r.stop)
	r.joined.Wait()
	seconds := time.Since(r.started).Seconds()
	if r.invalid.Load() {
		b.Fatal("production Search returned an inconsistent unaffected result")
	}
	var histogram contentionHistogram
	for i := range r.stats {
		histogram.merge(&r.stats[i])
	}
	return histogram, seconds
}
