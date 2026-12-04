package ruleix_test

import "time"

// Each factory owns its query and destination. Validation is outside the
// measured Search interval; setup completes before the writer starts timing.
func startMaintenanceReaders(factory func() (func(), func() bool)) *resourceProductionReaders {
	r := &resourceProductionReaders{stop: make(chan struct{})}
	ready := make(chan struct{}, len(r.stats))
	start := make(chan struct{})
	for worker := range r.stats {
		r.joined.Add(1)
		go func(worker int) {
			defer r.joined.Done()
			search, validate := factory()
			ready <- struct{}{}
			<-start
			for {
				select {
				case <-r.stop:
					return
				default:
				}
				before := time.Now()
				search()
				r.stats[worker].add(time.Since(before))
				if !validate() {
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
