# Ordered small-posting evidence

Decision and interpretation: [compact ordered postings](../../ordered-small-postings.md).
All data in this experiment are synthetic. No production payload dump is archived.

- `records/`: unprofiled measurements, profile top tables, hashes, exact version
  metadata, correctness digests, and final verification.
- `profiles/`: paired CPU/allocation profiles, plus live-heap snapshots exported
  while five completed small-control indexes or three production-control indexes
  remain reachable. Heap files include common fixture/runtime objects as well as
  indexes; use the retained-B/op controls for the collected fixture subtraction.
- `sources/`: first and bulk production patches, each added Go source, cached
  diagnostic patch, and standalone differential oracle. Patches use Base64 to
  preserve exact diff bytes without Git treating diff-context tabs as whitespace
  defects; the runner decodes them before applying. `.go.txt` avoids compiling
  archived experimental code as part of the library.
- `measure*.py`: exact serial experiment commands; all binaries must be built
  before timing starts. `summarize.py` reduces raw rows to median values.

Reconstruct and verify all production-source hashes without building:

```sh
python3 docs/experiments/ordered-small/reproduce.py /tmp/ordered-sources --sources-only
```

Build all variants and run the cross-version oracle:

```sh
python3 docs/experiments/ordered-small/reproduce.py /tmp/ordered-repro
```

Add `--measure` to run all archived measurement series after all builds finish.
The output directory must not already exist. These controls need several minutes
and enough memory for a five-million-row fixture plus three retained indexes.
No benchmark/profiling process should overlap another benchmark, build, check,
or pprof analysis.

For an existing final tree, quick controls are:

```sh
GOMAXPROCS=1 go test -run '^$' -bench '^BenchmarkOrderedSmall$/CompareBy=true/Slots=8/Search$' -benchtime=300ms -count=3 -benchmem .
GOMAXPROCS=1 RULEIX_ORDERED_ENTRIES=5000000 go test -run '^$' -bench '^BenchmarkOrderedSmallProduction$/Build$' -benchtime=3x -benchmem .
```

These quick commands run the retained release implementation, not a rejected
prototype. Use the reconstructed binaries for the before/after comparison.

Read a focused profile without an original binary (function names are embedded):

```sh
go tool pprof -top docs/experiments/ordered-small/profiles/cpu-bulk-true.pb.gz
go tool pprof -alloc_objects -top docs/experiments/ordered-small/profiles/alloc-eq-bulk.pb.gz
```

Use the matching reconstructed binary for annotated source or disassembly.
Initial `*-Search.cpu.pb.gz` profiles were collected with memprofilerate=1 and
must not be treated as representative CPU timings. The `cpu-*.pb.gz` focused
profiles use the default rate. Allocation-only 100,000-call profiles use rate=1;
their much slower timings are instrumentation overhead, not benchmark results.

The first generation adds no live-heap export; the heap harness adds only an
optional export after timing stops. Initial baseline/first benchmark files differ
in formatting, without different generator or timed-loop semantics. Source,
benchmark, and binary hashes preserve those distinctions.
