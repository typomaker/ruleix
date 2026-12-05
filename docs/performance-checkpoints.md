# Historical performance checkpoints

These historical measurements are archived from the canonical
[performance history](performance-history.md); they are not current release
performance guarantees.

## Significant checkpoints

These entries guide future comparisons but are not release-wide results.

| Date | Revisions | Result |
| --- | --- | --- |
| 2026-09-07 | `v0.8.2` to post-chunk-removal HEAD | Removing unused ID chunking restored Local parity while preserving an 11.27% Index improvement. |
| 2026-09-07 | Local cache policy | A 250,000-match warm query changed from 798 to 132 us/op and 124,921 to 0 B/op; retained memory increased from 2,344 to 1,076,008 B/Local by design. |
| 2026-09-03 | `f10fca5` to atomic-pair selector | Production candidates changed from 3,802 to 358, Index from 126.7 to 32.3 us/op, and Local from 12.1 to 1.59 us/op. Build changed from 25.0 to 798.6 ms and 12.57 to 118.34 MB/op; the owner accepted this search-first trade-off. |
| 2026-09-03 | `50f5696` to direct block scan | Focused lossy ordered build allocation traffic fell about 89% without a search allocation change. |
| 2026-09-02 | `328a45e` range aggregate | A focused 1,024-leaf range changed from 269,577 to 60,737 ns/op and 6,160 to 3,856 B/op. |
| 2026-09-01 | `a791a30` common ordered layout | Selective adaptive and unknown-estimate searches improved 15.0% and 12.2%; allocation classes were unchanged. |
| 2026-08-29 | `v0.8.1` to `72d496c` | Index changed from 43.14 to 33.66 us/op and 73,394 to 40,851 B/op; warm Local remained 564 ns/op with zero allocations. Build memory increased 4.9% and allocations 9.6%, later mitigated by the equality-class compiler. |
| 2026-08-24 | `v0.7.1` to `6499b0b` | A 7.5% Local regression was localized to an unnecessary lossy planning lookup in exact schemas and corrected before release. |
| 2026-08-24 | `v0.6.0` to `18a0bb2` | Index was within noise, but Local and parallel Local regressed 47.0% and 25.7%; the checkpoint was blocked and not treated as a release result. |
