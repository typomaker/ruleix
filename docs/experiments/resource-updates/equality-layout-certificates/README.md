# Stable equality layout controls

Before: directory-only candidate recorded in
[its source metadata](../equality-bitmap-directory/metadata.json).
After: `1b836f320bf038c5f7648d202b6c5a7dd079eca8`.
Both normal and cumulative-probe SHA-256 identities are in metadata.json.
Later insertion/deletion handle deltas are excluded.

Environment and commands match the
[directory comparison](../equality-bitmap-directory/README.md), excluding its
focused inline benchmark. Three interleaved pairs run sequentially for each
hold/public/isolated/primed-idle control. No tests, builds or profilers overlap
timed processes. External VM workloads remain active; host-summary.json records
sample counts, CPU ranges and original host-log hashes. No quiet-host claim.

Every raw benchmark sample, parsed sample and median summary is retained.
Summary maxima are medians of per-run maxima; they are not pooled worst cases.
[The focused report](../../../equality-layout-certificates.md) distinguishes
normal Search from instrumented probes, lists improvements and adverse signals,
and keeps full dirty compiler and broad Search gates open.
