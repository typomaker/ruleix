# Between optimization evidence

See [the maintained report](../../between-optimizations.md) for contracts,
interpretation, final measurements and verification. Each directory preserves
its own source identity, actual common fixtures, commands and samples.
Private production rows, executable binaries and temporary source clones are
excluded. CPU/allocation profiles are copied unchanged; coverage is gzipped.

| Phase | Purpose and outcome |
| --- | --- |
| `captured`, `captured-final` | Ordinary captured bounds; final formatting/control rebuild; candidate 1 accepted. |
| `prepared` | Initial lazy All/standalone candidate validation; profiles and short/long controls. |
| `prepared-final` | Earlier singleton cardinality rejection; retained lint failure and follow-ups. |
| `prepared-count-first` | Final singleton admission before capability checks; candidate 2 accepted. |
| `typed-tiny` | Tiny endpoint prototype; repeated-query regressions reproduced and profiled. |
| `typed-direct` | Built intermediate loop; untimed original-dump route census only, no acceptance timing. |
| `typed-inline` | Direct tiny loop; remaining large-group wrapper regression profiled. |
| `typed-dispatch` | Per-operand dispatch; full matrix, GC ablation and source/frame evidence. |
| `typed-gc-reset` | Shared normalized production benchmark setup; residual wide-control findings retained. |
| `typed-group` | Final once-per-source-group selection; complete original Typed kernel restored; candidate 3 accepted. |

## Reproduction

Use the source revisions and hashes in each `pair/prepared.json`, rather than
assuming a branch name identifies an uncommitted experimental source. The
candidate was an immutable pre-commit production snapshot. `source.patch.json`
contains the lossless patch from that phase's parent; apply it to a disposable
copy of the recorded parent and verify every production SHA256.

Common production/dispatch fixtures originate from the pinned harness revision
in `prepared.json`. Exact additional fixture source is retained in
`*.source.json` or `fixture-source.json`. Both binaries must receive identical
fixture bytes. The final phase explicitly supplies the synthetic fixture and
the production benchmark with pre-timing GC normalization; both hashes are
recorded. The comparison runner supports repeating `--native-fixture` for this
purpose, with the original single-fixture invocation still supported.

Use the shared `dispatch-candidates/run.py` preparation and measurement tools.
`selection.json`, iteration plans and per-suite metadata give the exact paths,
request counts and interleaving order. Final controllers, including earlier
phase commands and the untimed route audit, are archived verbatim in
`typed-group/controller-source.json`; adjust only disposable output paths.
Every measurement validates the original dump hash, binary hashes and common
scalar/digest checks before timing. Use the same exclusive benchmark lock and
Go-heavy workload serialization as the recorded commands.

Required private input SHA256:
`ad126179e389201fdacc5b2ab5ff202e76506340ee2d9b3f5207a96d14ec9472`.
Timed runs use Apple M1 Max, Go 1.27.3, GOMAXPROCS=1 and GOGC=100. The GC-off
ablation is diagnostic and explicitly labeled. Counts are calibrated or
case-specific confirmations; no default million-request run is required.

`archive.json` maps normalized/split text to original and archived hashes.
Source patches and exact fixture JSON preserve executable source independently
of normalized profile listings. All original negative samples and corrected
controls remain available; exploratory significance uses six samples per side
and does not apply multiplicity correction.
