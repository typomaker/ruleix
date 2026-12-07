# Stable release/current corrected-source comparison

[Maintained results](../../release-fixed-20261208-comparison.md) contain all
Search means/tails, independent follow-ups, Build/rebuild timing and memory.

## Reproduction

Use a new private task directory and provide the original private production
dump. R/REPO constants preserve exact original paths and must be adjusted on a
different machine. The shared release/public runners must be present. Source
revisions are frozen in request.json; staged/local files are not input.

workflow.py runs driver.py prepare, latency, memory and search serially. Each
heavy stage holds the shared exclusive nonblocking benchmark lock. Search uses
106 cases, six interleaved processes/variant, 150 ms calibration and a 100,000
call cap. The same fixtures are installed on both extracted production sources.

Test-only .go.txt probes must be copied to the private task directory as .go
before preparation. latency_probe_test.go times one target Build per process
without observers. lifecycle_probe_test.go separately samples heap; the parent
samples process RSS. Each mode has six independent processes per binary.
Input/schema loading is outside Build timing. Rebuild reuses the builder with
the old index alive; after construction it drops the old reference and runs GC
before retained-heap observation. Cold/warm/clean modes must not be pooled.

After the full matrix, confirm.py independently repeats every initial mean delta
above1%, p99.9 above10% or exploratory slower latency flag. Fresh follow-ups use
50,000 calls, other cases100,000. This repeats compact banks or generates only
the declared Fresh requests; there is no prebuilt million-request bank. Original
and confirmation samples remain separate. report.py verifies digests/PASS counts
and produces tables, exact rank statistics and memory summaries.

Memory after GC is incremental index-plus-builder heap above the input baseline,
not pure index size. RSS is whole-process sampled memory. Raw zero RSS exit-race
observations remain; derived post-GC RSS uses the last positive observation.
All source/fixture/module/binary identities, actual scheduling gaps, commands,
load samples and raw outputs are preserved under evidence/. Long text is split,
long JSON compacted and source/archive hashes recorded in archive.json.
Private input, executables and extracted source trees are excluded.
