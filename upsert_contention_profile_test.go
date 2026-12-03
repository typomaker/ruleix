package ruleix_test

import (
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"testing"
)

// Optional focused profiles start after population and the idle Search control.
// Subtract alloc-before from alloc-after to exclude initial index construction.
func startContentionProfile(b *testing.B) func() {
	b.Helper()
	directory := os.Getenv("RULEIX_UPSERT_PROFILE")
	if directory == "" {
		return func() {}
	}
	if err := os.MkdirAll(directory, 0755); err != nil {
		b.Fatal(err)
	}
	write := func(name, profile string) {
		file, err := os.Create(filepath.Join(directory, name))
		if err != nil {
			b.Fatal(err)
		}
		if err := pprof.Lookup(profile).WriteTo(file, 0); err != nil {
			b.Fatal(err)
		}
		if err := file.Close(); err != nil {
			b.Fatal(err)
		}
	}
	runtime.GC()
	write("alloc-before.pprof", "allocs")
	write("block-before.pprof", "block")
	file, err := os.Create(filepath.Join(directory, "cpu.pprof"))
	if err != nil {
		b.Fatal(err)
	}
	if err := pprof.StartCPUProfile(file); err != nil {
		b.Fatal(err)
	}
	runtime.SetBlockProfileRate(1)
	return func() {
		runtime.SetBlockProfileRate(0)
		pprof.StopCPUProfile()
		if err := file.Close(); err != nil {
			b.Fatal(err)
		}
		write("block.pprof", "block")
		runtime.GC()
		write("alloc-after.pprof", "allocs")
	}
}
