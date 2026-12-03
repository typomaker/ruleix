# Incremental mutable entry accounting

Indexes with Inspect retain a uint32 constraint count per live slot. Previously
prepareMutableSearch summed the complete counts slice while holding the Search
write lock on every Upsert and Sync. It now consumes an accumulated int total.

A successful Upsert subtracts each existing pending ID's old count and adds its
final count exactly once. Duplicate input IDs still resolve in input order;
intermediate replacements and deletions do not contribute to the total. Empty
lists delete immediately. Sync subtracts counts only for removed live slots.
Slot renaming preserves the total. Counts are changed only after validation,
policy fitting and posting-handle capacity checks succeed, so rollback needs no
additional accounting journal. Unobserved indexes retain no count slice and
keep the total zero, as before for their build statistics.

This removes O(allocated slots) accounting work from ordinary inspected updates.
It adds one int per Index, with no per-ID memory increase. It does not remove
other global compilation or maintenance work. The production-shaped contention
fixture does not use Inspect, so its earlier fingerprint results are not an
entry-accounting speedup claim. No new latency or memory savings are claimed.

The independent randomized model checks all native rule families, duplicate
IDs, multi-constraint values, explicit deletion and repeated generations against
public Inspector snapshots after each operation. Additional cases exercise
slot compaction, deletion/reinsertion in one batch, invalid input and unobserved
indexes. Existing hard-limit rollback tests also assert unchanged entry totals.

Validation on M1 Max, Go1.27.3: go test ./... passed (root 17.365s);
go test -race ./... passed (root 159.456s); full coverage run passed, with
4/4 changed executable lines covered. golangci-lint 2.12.2 using Go1.26
reported zero issues. These checks cover this accounting checkpoint; the
full mutable-index redesign remains active.
