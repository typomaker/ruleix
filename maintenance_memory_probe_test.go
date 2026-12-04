package ruleix_test

import (
	"os"
	"runtime"
	"sync/atomic"
	"testing"
)

// Enabled only for separate memory diagnostics. Sampling/forced collections
// perturb Search latency, so these runs cannot supply normal latency claims.
type maintenanceHeapControl struct {
	before       uint64
	peak         atomic.Uint64
	done, joined chan struct{}
}

func startMaintenanceHeapControl() *maintenanceHeapControl {
	if os.Getenv("RULEIX_MAINTENANCE_MEMORY") != "1" {
		return nil
	}
	runtime.GC()
	runtime.GC()
	var memory runtime.MemStats
	runtime.ReadMemStats(&memory)
	control := &maintenanceHeapControl{before: memory.HeapAlloc,
		done: make(chan struct{}), joined: make(chan struct{})}
	control.peak.Store(memory.HeapAlloc)
	go sampleSyncPeak(&control.peak, control.done, control.joined)
	return control
}

func (control *maintenanceHeapControl) finish(b *testing.B) {
	if control == nil {
		return
	}
	var memory runtime.MemStats
	runtime.ReadMemStats(&memory)
	maximum := max(control.peak.Load(), memory.HeapAlloc)
	close(control.done)
	<-control.joined
	maximum = max(maximum, control.peak.Load())
	runtime.GC()
	runtime.GC()
	runtime.ReadMemStats(&memory)
	b.ReportMetric(float64(control.before), "maintenance-before-heap-B")
	b.ReportMetric(float64(memory.HeapAlloc), "maintenance-after-heap-B")
	b.ReportMetric(float64(int64(memory.HeapAlloc)-int64(control.before)), "maintenance-retained-change-B")
	b.ReportMetric(float64(maximum-control.before), "maintenance-observed-peak-extra-B")
}
