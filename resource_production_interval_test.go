package ruleix_test

import (
	"os"
	"testing"
	"time"
)

// Arrival spacing is benchmark configuration, not an Index throttle. The default
// preserves earlier runs; slower identical arrivals avoid an overloaded control.
func resourceProductionInterval(b *testing.B) time.Duration {
	b.Helper()
	text := os.Getenv("RULEIX_RESOURCE_INTERVAL")
	if text == "" {
		return 25 * time.Millisecond
	}
	interval, err := time.ParseDuration(text)
	if err != nil || interval <= 0 {
		b.Fatal("RULEIX_RESOURCE_INTERVAL must be a positive duration")
	}
	return interval
}
