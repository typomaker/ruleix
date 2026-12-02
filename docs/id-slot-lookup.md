# Persistent ID-to-slot lookup

The restored `map[ID]uint32` removes the full live-ID scan from Upsert planning.
Resolution now costs expected O(batch size), including duplicate-ID processing.
This does not make the entire Upsert proportional to batch size: posting removal
and search preparation still perform the global work described in
[in-place synchronization](incremental-sync.md).

Build initializes an independent map. Failed validation or Lossy fitting does
not change it. Successful insertions/replacements assign their final slots;
explicit deletion and Sync remove entries. Slot compaction clears and refills
the existing map while assigning order-preserving slots under the writer lock.
Search continues to read the values table, not the map.

The owner explicitly approved retained lookup storage as a tradeoff for avoiding
the scan; the earlier decision to remove lookup storage is superseded. No posting
payload or source constraints are copied into this map. Go map overhead depends
on ID type and population. Deleting entries does not guarantee bucket capacity
is released; this version reuses that capacity across refreshes.

Validation covers map/live/value invariants across repeated generation changes,
slot compaction, duplicate delete/reinsert operations, and failed batches. The
existing hard-limit rollback and concurrent public Search/update tests also run.

## Validation and memory cost (2026-12-03)

Baseline: c3b68bd4548d09d2b0455c0089f3befc7c5e1cc5; candidate: this checkpoint.
Apple M1 Max, Go 1.27.3, GOMAXPROCS=1. Existing BenchmarkSyncRetained, 4096
integer IDs, five retained indexes and three repeats (`-benchtime=5x -count=3
-benchmem`): median retained heap increases from 107544 to 255368 bytes per
index, approximately 144KiB extra. This is the explicitly accepted lookup
storage cost, not a second posting index. These heap controls do not establish
an operation-latency claim.

`go test ./...` and focused race checks (ID slots, concurrent updates, hard-limit
rollback) pass. Golangci-lint v2.12.2 with Go 1.26 reports zero issues. Changed
executable-line coverage is 8/8 (100%) against the baseline. `git diff --check`
and the 500-line file limit pass.
