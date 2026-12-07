import json,pathlib,subprocess,shutil,hashlib
R=pathlib.Path('/private/tmp/ruleix-build-heap-audit-20261208');REPO=pathlib.Path('/Users/albertsultanov/Project/ruleix');d=json.loads((R/'attribution.json').read_text());meta=json.loads((R/'prepared.json').read_text());expected=meta['production_sha256'];assert expected=={p.name:hashlib.sha256(p.read_bytes()).hexdigest() for p in REPO.glob('*.go') if not p.name.endswith('_test.go')}
for mode in ['cold','clean-rebuild']:assert '\nPASS\n' in (R/mode/'profile-run.txt').read_text()
assert '\nPASS\n' in (R/'census-run.txt').read_text()
for mode in ['cold','rebuild']:
 c=d['census'][mode];assert c['all'][0]['reserved_sources']==25948 and c['all'][0]['visited_sources']==21 and c['all'][0]['unique_pairs']==18 and c['all'][0]['shared_pairs']==c['all'][0]['published_classes']==1
normal=json.loads(pathlib.Path('/private/tmp/ruleix-release-fixed-20261208/comparison.json').read_text());normal_memory={x['scenario']:x['candidate'] for x in normal['memory']}
p=REPO/'docs/build-heap-buffer-audit.md';text=p.read_text();assert '## Measurements' not in text
text+='''
## Measurements

All MB below are decimal (1,000,000 bytes). Build-filtered profile totals match
the target-call MemStats allocation counters to within 64 bytes. Unfiltered
profile differences include profile-encoding allocations and must not be used
as Build totals. The normal-rate lifecycle reference is unchanged:

| Mode | New allocations MB | Additional observed peak heap MB | Additional retained heap MB |
| --- | ---: | ---: | ---: |
'''
for scenario in ['cold','warm-rebuild','clean-rebuild']:
 x=normal_memory[scenario];text+=f"| {scenario} | {x['stage_allocated_bytes']/1e6:.4f} | {x['peak_above_input_bytes']/1e6:.4f} | {x['retained_above_input_bytes']/1e6:.4f} |\n"
text+='''
Peak/retained increments are above the loaded input/schema baseline and include
the reusable builder. Warm without GC retains dead first-build allocations;
clean rebuild collects those first but still keeps the old index alive during
construction. A pool can lower new allocations while keeping the same bytes
live in a workspace; measure absolute peaks and post-GC retention as well.

The library already reserves using the last successful Build's node statistics,
with five percent headroom. It remembers sizes, not reusable output buffers.
That accounts for much of the 10.29 -> 4.17 MB allocation reduction on rebuild.

| Allocation origin | Cold allocated MB | Rebuild allocated MB | Fate / ownership |
| --- | ---: | ---: | --- |
| Equality offsets and set-array construction | 8.0281 | 2.0114 | Cold site retains 2.1755 MB. Rebuild's preallocated arrays (1.3123 MB) and maps (0.6991 MB) belong to the returned index. |
| All equality-class compilation | 0.8742 | 0.8742 | Entire allocation is build-local. Main map reserve alone is about 0.8738 MB. |
| Small equality ID slices | 0.7782 | 0.7782 | 0.4823 MB remains live; up to 0.2959 MB is replaced/temporary allocation, not all necessarily reusable at the right time. |
| Roaring array-container growth | 0.3021 | 0.3021 | Mixture of final and replaced containers; ownership must be proven before reuse. |
| External-ID lookup scratch map | 0.0872 | 0.0436 | Not stored in Index; final external-ID values slice is separate and must remain owned by Index. |
| Interner map insertion | 0.0093 | 0.0093 | Map is build-local; its canonical bitmap values are published through Index and cannot be recycled. |
| Small-Between endpoint positions | 0.0061 | 0.0061 | Temporary from/until arrays; published bound keys/values are separate. |

The cold equality construction site's allocated-minus-retained difference is
5.8526 MB. On rebuild its allocation is almost entirely retained output, because
capacity hints already avoid repeated set-array/map growth. These are allocation
sites, not additive inclusive call-stack totals. The table avoids double-counting
child allocation sites. Profiled retained rebuild totals are net additions with
the old index alive, including replacement of the prior builder hint slice;
they are not a second measurement of one isolated index's size.

## Ranked opportunities

### 1. Correct equality-class reservation before adding a pool

`bitmap_intern.go` reserves `occurrences` using the sum of
`equalitySourceCount()`. In `eq.go` that is one plus every equality value.
`visitEqualitySources()` instead skips inline sources with source==0. The
read-only census finds:

| Reserved source count | Visited sources | Distinct pairs | Shared pairs / published classes |
| ---: | ---: | ---: | ---: |
| 25,948 | 21 | 18 | 1 / 1 |

Both cold and rebuild have the same counts. There are 25,911 Customer equality
keys, but most are inline postings, so the upper bound is a poor allocation
hint. The profile attributes roughly 874 KB to this compilation pass and zero
retained bytes afterward. Its pairs slice is only 144 bytes; pooling that slice
is not the useful target.

First compare an exact count of actually visited/nonzero sources against the
existing implementation. Counting can scan the immutable sets or be integrated
into existing build traversal without adding retained Index state. Avoid merely
capping the reserve: dense bitmap schemas could then incur repeated map growth.
No class or Search algorithm needs to change; preserve the sorted class assignment.

The allocation reduction ceiling is approximately 0.87 MB per Build: about 8.5%
of cold allocations and 21% of rebuild allocations. These are profile-derived
opportunities, not measured results of an implemented correction. Peak reduction
must be measured; warm-no-GC can benefit from avoiding the first Build's dead
map as well as the second's. Pooling the current oversized map would retain
hundreds of KB for 18 pairs and is a poor first choice.

### 2. Explore bounded reuse of replaced small posting buffers

The small-ID site allocates 778,176 bytes and retains 482,320 bytes in both
modes. Replaced arrays and arrays discarded on conversion to Roaring give an
upper bound of 295,856 bytes per Build, approximately 7.1% of rebuild allocation
traffic. Actual reuse depends on the sequence of growth/free events.

A candidate can reuse capacity-2/4/8/16/32 uint32 arrays only after copying to a
replacement or completing bitmap conversion. Never return the final `small`
slice while a published index can read it. Current cloning paths copy small
arrays; streaming, physical aliases and every mutation path still need an
explicit ownership audit before returning old buffers.

Keep freelists bounded. Pool bookkeeping can exceed the tiny payload savings;
putting []uint32 into an interface may also allocate a slice header. Prototype
fixed-array pointer buckets or build-local scratch without enlarging published
Index state. Compare actual allocation/peak/retention, not only pool hit counts.
Test duplicate and out-of-order IDs, growth at every boundary, 32->33 conversion,
old-index concurrent readers, streaming/lossy transitions and repeated builds.

### 3. Treat cold equality-array growth as a separate construction experiment

This is the largest cold-only waste (5.85 MB at the equality construction site),
but the final arrays and key maps are the index itself. Clearing/reusing them
for the next Build would corrupt the previous index. Rebuild already avoids
most growth through existing hints.

The Customer set vector has 25,911 entries of 48 bytes each. Cold capacity is
30,720 (230,832 bytes of raw spare slots); rebuild capacity is 27,206 (62,160
spare bytes). A different growth schedule, chunked construction followed by
ownership transfer, or conditional final compaction can be investigated. Each
has copy/slack costs and must preserve the one-pass iterator contract. Final
compaction alone adds another allocation during Build; slices.Clip only changes
a slice header and does not free the backing storage.

The published small-ID vectors contain 89,765 IDs with total capacity 115,452:
102,748 raw capacity bytes are unused. A compact index-owned arena could reduce
retained overhead, but copying into that arena after construction adds transient
heap first. It is not a buffer that can be returned to the next builder while
older indexes remain live. Do not mix this retained-layout experiment into the
small-buffer reuse trial.

### 4. Smaller build-only workspaces

- External-ID lookup map: about 43.6 KB per rebuild. Clear all keys on success,
  error and iterator panic; keep first-insertion ID order and detach output
  values. A retained builder map can simply move bytes from temporary to retained
  heap. Measure cold/warm/clean absolute peaks and bound retained capacity for
  grow-then-shrink workloads and pointer-bearing comparable ID types.
- Interner tables: about 9.3 KB of direct map allocation on this dump. Clear all
  canonical/collision references and reset source numbering before reuse. Reuse
  the table, not the referenced immutable bitmaps. Cloned bitmap storage is a
  separate ownership category and is not included in that 9.3 KB opportunity.
- Small-Between temporary position arrays: about 6.1 KB across the two ranges.
  A shared pair of temporary buffers can save about 3 KB here; keep final keys/
  values independent and clear scratch on every fallback, including too many
  distinct bound pairs. This is lower priority on the current dump.
- `between_compact.go` already shares one uint32 work buffer across compactors
  within a Build. The large-block compactor work path does not allocate on this
  dump, so it is not an explanation for the observed production peak.

## Proposed experiment order and admission checks

Start with reservation correctness, then the bounded small-posting buffer trial;
keep them separate. Consider the larger cold construction change only after
those results. Smaller maps/position buffers need evidence that saved allocation
is worth retained scratch and added branches.

For each candidate, freeze a baseline and private candidate with common public
fixtures. Repeat cold/warm/clean Build timing and memory at normal sampling,
including absolute heap/RSS, cumulative allocations, old-index overlap and
post-GC index-plus-builder retention. Capture matched allocation/live profiles.
Use six interleaved samples under the shared exclusive benchmark lock.

Verify the original production scalar/digest oracle and all 106 public Search
controls (matched requests, early misses, late empty intersections, widths
1/5/15/16/32/64/100), with independent repeats for apparent regressions. Build-only
changes can still affect compiled code placement; prior miss regressions make
this gate necessary. Include dense bitmap source counts, forced fingerprint
collisions, nested All, observed modes, failed builds preserving hints, one-pass
iterators, dataset growth/shrink and concurrent readers of the old index.

An accepted source change needs tests/vet/lint/race, at least 90% changed-line
coverage, measured memory benefit, and no reproduced Search regression. No
implementation or candidate performance claim is accepted by this audit.

## Evidence

[Profile/census sources, raw data and reproduction](experiments/build-heap-buffer-audit-20261208/README.md).
'''
assert len(text.splitlines())<=500;p.write_text(text)
D=REPO/'docs/experiments/build-heap-buffer-audit-20261208';D.mkdir()
for p in R.glob('*.py'):shutil.copyfile(p,D/p.name)
for p in R.glob('*.go'):shutil.copyfile(p,D/(p.name+'.txt'))
subprocess.run(['python3',str(REPO/'docs/experiments/dispatch-candidates/archive.py'),str(R),str(D/'evidence')],check=True)
(D/'README.md').write_text('''# Build heap buffer audit evidence

[Maintained ownership findings and experiment plan](../../build-heap-buffer-audit.md).
This audit makes no production changes and accepts no performance experiment.

## Reproduction

Use a new private task directory and provide the original private production
dump. R/REPO/OLD constants preserve original paths and must be adjusted elsewhere.
The shared public-production runner and the prior comparison's frozen public
fixtures/heap helper are required. The dump hash is checked before compilation.

run.py extracts only production Go files and module manifests from the frozen
revision, installs common public fixtures plus build_profile_test.go, and builds
one diagnostic executable. Profiling uses -test.memprofilerate=1. Cold and
clean-rebuild are separate processes, with two GCs before before/after profile
snapshots. The old index remains alive in the post-rebuild snapshot. Input,
profile-writing and other non-Build stacks are excluded through pprof focus.
Do not use these instrumented timings/absolute heap readings as normal-rate
Build latency/peak measurements; the prior release-fixed report is the baseline.

The initial source-list request for newEqualityIndex found no matching cold
allocation stack because that zero-capacity allocation is inlined/empty. Its
nonzero exit and initial workflow log are preserved. resume.py keeps the completed
cold profiles, runs clean-rebuild and treats absent optional source listings as
nonfatal. Both profile runs pass; no timed or heap sample is discarded.

census.py creates a separate copy of the same production sources and adds two
test-only census files. It verifies production hashes remain identical, then
reads counts/capacities after cold and reused-builder builds. It does not patch
production code. Copy archived .go.txt probes to .go in the private task directory
before running. extract.py produces compact byte attribution and census JSON;
report.py checks PASS/source identities and creates the maintained tables.

Heavy commands run serially under /private/tmp/ruleix-benchmark.lock. prepared.json
contains production/fixture/executable identities and Go version. run.py and
resume-commands.json preserve commands; initial optional-list failure output is
kept. Raw profiles contain function/source metadata; source listings are retained
for direct review. Profile percentages use unfiltered totals by default: use the
Build-filtered root cumulative bytes when calculating Build shares.

No private input, executables or extracted production source trees are committed.
Archive manifests record text normalization and source/archive hashes. Long text
is split, long JSON compacted and raw heap profiles preserved. Reuse candidates
and projected savings are hypotheses for future experiments, not measured fixes.
''')
print('Verified profile and census audit; report',len(text.splitlines()),'lines')
