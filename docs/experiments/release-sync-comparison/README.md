# Reproduce the release/Sync comparison

Run from the repository root in a dedicated checkout. These commands overwrite
this experiment's generated snapshots, metadata and results; preserve the
committed evidence before running a new measurement.

1. `python3 docs/experiments/release-sync-comparison/setup.py`
2. `python3 docs/experiments/release-sync-comparison/build.py --race`
3. `python3 docs/experiments/release-sync-comparison/smoke.py`
4. Run both race binaries below as validation, never as timing evidence.
5. `python3 docs/experiments/release-sync-comparison/run.py`
6. `python3 docs/experiments/release-sync-comparison/report.py`
7. `python3 docs/experiments/release-sync-comparison/audit.py`

Race validation uses RULEIX_COMPARE_SIZE=38098, RULEIX_COMPARE_RETIRED=60,
RULEIX_COMPARE_READERS=1, GOMAXPROCS=4 and GOGC=100. Select method=rebuild for
release-race.test and method=cycle for current-race.test. Execute sequentially:

```sh
RULEIX_COMPARE_SIZE=38098 RULEIX_COMPARE_RETIRED=60 RULEIX_COMPARE_READERS=1 \
RULEIX_COMPARE_METHOD=rebuild GOMAXPROCS=4 GOGC=100 \
/tmp/ruleix-release-sync-compare/release-race.test -test.run='^$' \
-test.bench='^BenchmarkReleaseSyncComparison$' -test.benchtime=1x -test.v
```

Then use RULEIX_COMPARE_METHOD=cycle and current-race.test for the other binary.
Ordinary binaries use the same Go toolchain/dependencies; no production sources
are patched. Current initial loading uses one bulk Upsert+Sync outside timing;
measured complete refresh feeds4096-ID batches. Release uses a warm reusable
Builder and keeps the prior Index alive until atomic replacement.

The full run performs48 fresh-process controls. Do not overlap it with builds,
other tests/benchmarks, lint or profile analysis. Peak diagnostics perturb
scheduling and must not supply ordinary Search-latency conclusions. The report
keeps those separate. All input remains live, approximately1.4095GB at5M IDs.
