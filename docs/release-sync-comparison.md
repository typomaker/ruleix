# Release full rebuild versus current Sync

The owner requested comparing current Sync with a full Build from the latest
release. The latest tag advertised by origin is v0.10.1, peeled commit
a859f9d15e8ff98575d0e7ae4bb2c77fb46491c4 (2026-11-18). The GitHub releases API
was unavailable without authentication; git ls-remote --tags origin verified
the available release tags. Current implementation: c665d9c66eeb56e879e5886d837554dc611fba19.
No production implementation changes are part of this comparison.

## Comparable operations

The shared production fixture starts with5M IDs plus an unaffected wildcard
probe. Final sets either preserve every ID or retire the first60%, leaving
2,000,001 IDs. Input generation/schema/getters are identical in both binaries.
The input slices remain alive throughout both operations and memory samples.

- Sync-only prepares the next generation through public Upsert in4096-ID
  batches outside the measured window, forces two collections, then times Sync.
  Excluded feeding time is reported explicitly; this is not a full refresh.
- Upsert+Sync times the complete public4096-ID-batch feed and final Sync without
  an intermediate forced collection.
- Release Build uses the same reusable Builder that built the old index, with
  warm statistics. It consumes the complete final data set through iter.Seq2,
  keeps the old immutable index alive/searchable until the new one is complete,
  then atomically replaces the application-held pointer. Isolated runs also
  keep the old index alive until replacement.

Initial index construction is outside the operation timer. Heap above the
fixture is recorded for the loaded and resulting state; it includes request
pools and validation buffers, so it is not an exact payload-only byte count.
Absolute before/after/observed peak heaps are also reported: comparing only
extra peak would hide different baseline Index memory between the release
and the mutable implementation.

## Validation and controls

One unchanged query runs continuously in three reader goroutines. The result
must remain identical across publication/replacement. Two further final-query
controls cover an originally matching retired ID and a surviving ID. Their
expected results independently filter the original matching IDs by the retired
prefix. Initial/final SHA256 result digests must match across both versions.
This checks the transition; existing library tests cover operator semantics.

Go1.27.3, Darwin/arm64, M1 Max64GB, GOMAXPROCS=4/GOGC=100, default memory limit.
Exact latency and sampled memory runs use separate processes; the latter sample
heap every250us and must not supply ordinary Search-latency claims. Two forced
collections precede and follow each operation. Report raw counts and maxima
alongside percentiles; short Sync windows are not extreme-tail certification.
Use1x per exact leaf and balanced version/method orders. No performance job
runs alongside another benchmark, build, test, lint or profile analysis.

Shared harnesses, version adapters, frozen executed sources, module graphs and
commands are stored in [the experiment directory](experiments/release-sync-comparison/).
The complete source snapshots and raw validation/results are archived there.

## Results

All 48 production transitions pass; every control has two balanced process
observations. 24 small-fixture transitions and both active-reader race controls
pass. Initial/final result digests match across versions and methods.
Durations below come only from normal, unsampled runs. Values are medians
of two runs; percentiles are run percentiles, not pooled distributions.

| Final set / mode | Release full Build s | Sync-only s | Complete Upsert+Sync s |
| --- | ---: | ---: | ---: |
| 5M to 2M, isolated | 2.714 | 2.004 | 7.859 |
| 5M to 2M, three readers | 2.750 | 2.238 | 8.467 |
| 5M to 5M, isolated | 6.209 | 0.049 | 15.203 |
| 5M to 5M, three readers | 8.300 | 0.049 | 16.532 |

Sync-only preparation is excluded from that operation: it takes public Upsert
batches over every surviving ID before timing. Complete-cycle figures include
that work and do not insert a forced GC between feed and Sync.

| Final set | Release collected heap above fixture MB | Current MB |
| --- | ---: | ---: |
| 2M | 100.47 | 229.98 |
| 5M | 129.78 | 308.15 |

The loaded 5M state is130.68MB above fixture for the release versus308.27MB
for current (about2.36times). The final 2M state is100.47/229.98MB (2.29times).
These include request pools and validation buffers, held consistently across
the operation; input alone is approximately1.4095GB in each process. MB/GB here
are decimal units. This is materially different from the earlier+0.28% figure,
which compared current against an already mutable0997375, not v0.10.1.

### Sampled peak heap

Only separate memory-diagnostic runs contribute to this table. It reports
absolute process heap including the same1.4095GB input fixture, not RSS or a
proven peak bound. Sampling changes timing, so sampled duration/latency values
are deliberately excluded from timing conclusions.

| Final set / mode | Release Build peak GB | Sync-only peak GB | Complete cycle peak GB |
| --- | ---: | ---: | ---: |
| 2M, isolated | 1.877 | 1.980 | 3.326 |
| 2M, three readers | 4.433 | 3.478 | 4.076 |
| 5M, isolated | 1.997 | 1.718 | 3.381 |
| 5M, three readers | 4.892 | 1.756 | 3.988 |

For the 2M isolated transition, peak above the fixture is about467MB for
release rebuild,570MB for Sync-only and1,916MB for the complete current cycle.
With readers, the complete current cycle has a lower observed peak despite
its larger collected footprint; reader throughput/allocation and GC headroom
contribute to whole-process measurements. These are not just copied-index bytes.

### Search during the operation

| Final set, three readers | Release Build p99 ms | Sync-only p99 ms | Complete cycle p99 ms |
| --- | ---: | ---: | ---: |
| 2M | 25.428 | 5.374 | 3.015 |
| 5M | 24.642 | 2.884 | 2.687 |

Both strategies allow Search to continue: the release builds a different index
while readers retain the old one; current publishes shared immutable versions.
The complete code versions also have different Search kernels. These results
therefore do not isolate Sync or removal of a writer lock as the sole cause of
the Search difference. Raw maxima, counts and allocations remain in results.

## Interpretation

The full-refresh workload does not currently show a general RAM or total-time
advantage for incremental synchronization over the release. Sync-only is a
cleanup phase, not a substitute for measuring generation ingestion. Current
has faster Search on this fixture and supports immediately visible partial
updates, but its persistent update bookkeeping is a substantial cost.
Source inspection shows a persistent map[ID]uint32 slots table and reverse
bookkeeping absent from the immutable released Index. Compaction calls
clear(ix.slots) and repopulates that same table rather than constructing a
smaller replacement. The earlier isolated 5M UUID-to-slot map control measured
178.59MB for a native map, consistent with the large loaded-state difference;
this is component evidence, not a new per-object heap-profile attribution.
[Existing component control](experiments/atomic-publication/adaptive-dictionary-storage/summary.json).
No implementation is changed or automatically rejected by this comparison.
The previous mutable-baseline memory claim must not be used as evidence of
savings against the released immutable-index/full-rebuild workflow.

## Verification and reproducibility

Both isolated source trees pass go mod verify and use the same Roaring2.26.0
and Go1.27.3. All24 small-fixture matrix cases pass, including sampled memory
and both publication methods. Active-reader race checks pass for release Build
and current complete cycle at38,098 IDs; their instrumented timings are not
performance evidence. All48 five-million-ID runs complete successfully and
match cross-version initial/final SHA256 result digests.

The benchmark template's latest-results comment is updated after measurement;
executed-current and executed-release preserve the exact pre-comment files
whose SHA256 values and binary hashes are in metadata.json. The production
source revisions remain unchanged. No staged Roaring work is part of this task.
