# Equality bitmap source directory

Equality compilation now keeps a numeric directory of the set offsets that
actually own a Roaring bitmap. Inline one-ID and small-array sets have no bitmap
and require no interning or COW preparation. Previously every such set was still
visited in interning, COW preparation, source counting, class visitation,
class assignment and writer fingerprint collection.

The directory is a lazily allocated Roaring bitmap of uint32 offsets, not a
second user-key dictionary or a per-ID constraint list. Dictionary operations
maintain it when a set is promoted, explicitly materialized, assigned, packed,
erased or restored by rollback. Prepared erasure uses its existing source-only
relocation plan to update both moved sets and their offsets. Native insertion,
quantized rebuilding and fallback mutation use the same update primitives.
An empty directory is released. Slot renaming preserves set offsets and needs
no directory rewrite.

Compiler paths enumerate bitmap-backed sets and the wildcard. Class-map reserve
now reflects actual bitmap sources rather than every inline set. Distinct
pointers still receive collision-checked content equality, and COW readiness
retains its separate protocol. This does not change public Search lookup or the
representation of its equalitySet array.

Constructed indexes certify the directory immediately and keep it current.
Private literal indexes use a read-only scan until compilation establishes their
directory. Detached fingerprint preparation never initializes published metadata.
The numeric metadata is writer-owned; mutation happens during publication or
while constructing an unpublished index. Rollback uses the same assignment and
erasure operations, so its directory follows the actual restored dictionary,
including any valid packing order changes.

The new pointer follows the existing equalityIndex fields and its validity flag
uses count padding. DWARF confirms get=8, wildcard=16 and values=80 remain
unchanged for eqRule[syncConstraint,int,int]. Its header grows from 160 to
168 bytes; the writer-only universe counter moves from 152 to 160. Actual
numeric-directory retention, peak memory and performance comparisons remain
under measurement; header size alone is not a retained-memory budget claim.

## Checks and measurement scope

Full functional tests pass (root 13.668s, 94.2% statement coverage), full race
passes (186.375s), lint reports zero issues, and changed executable-line coverage
is 136/141 (96.45%). Tests cover promotion, forced bitmap sets, unions, numeric
replacement, tail packing, inline packing, deletion, rollback, cold literal
fallback, and a 10,000-inline-value source count with one materialized bitmap.
Existing independent full-family, fitting, Search/Upsert/Sync and alias tests pass.

The parent is 8434155a3e3db0a16f3ca879f8a3ed4d9a85d966. The same focused
benchmark is compiled in both worktrees for 1,000, 100,000 and 1,000,000 inline
values. It measures interning, equality classes and COW preparation, excluding
input construction. Production-shaped 5M/patch16 paired controls separately
measure writer hold, total Upsert, active Search and primed idle Search. Normal
binaries carry no timing fields; hold probes use an identical cumulative overlay.
No tests/builds/profilers run concurrently with timed jobs.

Three interleaved process pairs of the focused benchmark, each using
GOMAXPROCS=1, -benchtime=300ms -count=3, produce these median before/after
results (nine samples per revision/size):

| Inline values per dictionary | Time | Allocation | Allocs |
| --- | ---: | ---: | ---: |
| 1,000 | 20,416/618.8ns | 110,224/1,216 B/op | 22/14 |
| 100,000 | 1,543,629/655.9ns | 6,991,088/1,216 B/op | 526/14 |
| 1,000,000 | 24,922,278/641.3ns | 111,838,192/1,216 B/op | 8,206/14 |

This isolated compilation benchmark does not include full Upsert or Search.
Three matched production-shaped cumulative-probe pairs (5M, patch16 changed,
three readers, GOMAXPROCS=4, 100 writes at 100ms) measure hold p50
0.4178/0.4260ms and p99 0.5407/0.5571ms. Most fixture values are already
bitmap-backed, so this path does not show the sparse-dictionary improvement.
Normal public controls (three interleaved pairs, 1,000 writes at 25ms) report
Search p50 5.767/5.767ms, p99 20.447/18.350ms, p99.9 32.506/32.506ms,
median of per-run maxima 34.333/57.098ms and throughput 492.3/491.0 calls/s. Update rate is
40.03Hz on both sides. The worse median maximum remains an open regression signal,
requiring reproduction and comparable profiling before acceptance or rejection.
Isolated Upsert measures 0.9082/0.9308ms, 803,183/803,354 B/op and
2,075 allocations on both sides. Primed idle controls report p50 5.636/5.505ms, p99 10.486/10.224ms,
p999 15.729/11.010ms, median maximum 29.578/22.046ms and throughput
514.4/516.4 calls/s. Reader allocation is 4,022,622/4,022,615 B/call. No local
checks/builds run during timings; external VM CPU is sampled.

Raw completed measurements and exact frozen source/binary identity are in
[the evidence directory](experiments/resource-updates/equality-bitmap-directory/).
The candidate is the parent plus the source patch and new sources recorded in
metadata.json; later source edits must not be attributed to these binaries.

This removes unrelated inline-set traversal from
bitmap/compiler paths, but handle preflight/application and other global
class/alias/execution/Inspector dependencies still require incremental work.
The complete active redesign and Search/memory/maintenance gates remain open;
no whole-goal completion or Search regression acceptance is claimed.

The active-Search per-run maxima are before 33.950/34.333/61.148ms and
after 57.098/39.010/57.883ms. The quoted median maxima are not the worst
observed sample or a pooled quantile. The baseline also exhibits a 61ms event;
these samples alone do not identify a candidate-specific causal mechanism.
