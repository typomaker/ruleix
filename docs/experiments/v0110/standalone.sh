#!/usr/bin/env bash
# Build the same public probes against each revision, without a Local shim.
# Run from the repository root with a new directory under .tmp as argument.
set -eu
dest=${1:?supply a fresh output directory under .tmp}
mkdir "$dest"
for rev in v0.10.1 v0.10.15 "${2:-HEAD}"; do
    out="$dest/$(git rev-parse --short "$rev^{commit}")"
    mkdir "$out"
    git archive "$rev" -- go.mod go.sum '*.go' ':!*_test.go' | tar -xf - -C "$out"
    cp production_{dump_schema,dump_workload,batch,batch_cohort,batch_stream,batch_stream_checks,public_oracle,public_digest,dump_local_differential,public_benchmark}_test.go "$out/"
    for name in latency_probe lifecycle_probe boundary_audit redundant_production_miss; do
        git show "v0.10.14:docs/experiments/release-fixed-20261208/${name}_test.go.txt" > "$out/${name}_test.go"
    done
    for name in scale_model scale_memory; do
        cp "docs/experiments/ten-million-memory/${name}_test.go.txt" "$out/${name}_test.go"
    done
    cat > "$out/heap_test.go" <<'GO'
package ruleix_test
import "runtime"
func heapAlloc() uint64 { var m runtime.MemStats; runtime.ReadMemStats(&m); return m.HeapAlloc }
GO
    cp docs/experiments/v0110/scale_profile_test.go.txt "$out/scale_profile_test.go"
    go -C "$out" test -c -o standalone.test .
done
