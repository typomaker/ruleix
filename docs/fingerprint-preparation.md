# Transaction-local fingerprint preparation

CPU profiles of the prepared-payload checkpoint place about 4.15 of 4.96
update-focused CPU-seconds in Bitmap.Checksum across 100 isolated 5M patch16
updates. This implementation connects source-only fingerprint work to Upsert
before the Search write lock. It is an intermediate step toward the approved
dirty-publication design, not final acceptance.

## Ownership and cache lifetime

Each exact writer transaction allocates its own map from immutable bitmap
pointers to checksum/cardinality pairs. The read-only native leaf visitors cover
equality, exclusions, ordered postings and aggregates, both Between sides and
all CompareBy operators. Pointer aliases are deduplicated. As in the existing
per-pass interner, only cardinalities >=256 are cached; small postings remain
cheaper to hash directly. No constraint values, duplicate key dictionary or
retained Index cache is added.

Preparation first reads current native sources. Equality/wildcard plans collect
fingerprints after their detached replacements are complete; private ordered
clones are visited after their native mutation finishes. Search can continue
reading the original complete batch. Source checksums do not alter ownership
flags or data. No published bitmap is cloned to mark its source flags.

The prepared map is passed through private buildOptions into the existing
collision-checked bitmap interner. Cached semantic checksum/cardinality pairs
replace its large-bitmap checksum computation; canonical Equals checks remain.
New derived/unprepared bitmap objects use the normal fallback. The map is
released after search preparation and never stored in Index or query contexts.

## Invalidation and remaining coarse paths

Slot compaction mutates bitmap IDs in place. If publication compacts slots, the
entire prepared map is discarded before compilation. Current raw MemoryLimit
policy roots are conservatively excluded: fitting may change prepared contents
without a revision event. They retain the existing explicit coarse fitting/hash
path until policy revisions and dirty dependencies are integrated. Sync does
not yet use source-only fingerprint preparation.

This cache does not remove global search compilation, alias/class compilation,
execution descriptors, Inspect updates or dictionary/ID/handle publication from
the write lock. It also recomputes current large-source checksums per writer
transaction, including unchanged sources. Total Upsert CPU is lower priority
than Search pauses, but its actual increase/decrease must still be measured.
Only dirty resources should need preparation in the final ordinary path.
Numeric inverse columns remain unattached; no full goal completion is claimed.

## Verification

Full go test ./... passes (root 14.152s); full GOMAXPROCS=4 go test -race ./...
passes (root 159.955s); golangci-lint reports zero issues. Added/changed executable
coverage against 4ef75ab is 71/71 (100%). Existing exact/Lossy randomized models,
rollback, packed bounds, handle capacity/reuse and generation tests still pass.

New controls verify every cached current/prepared large bitmap against actual
native checksum/cardinality after application and before rollback, with large
aliases and each native family. They verify policy exclusion, nil/small-source
handling, pointer deduplication, large ID renaming against an independent
immutable build, and concurrent public readers during repeated large-posting
updates. Search keeps its existing layouts and common read lock.

[Paired measurements](fingerprint-preparation-evidence.md) record exact-root
patch16/5M write hold p50 51.380/2.228ms and normal-GC Search p99 58.720/24.642ms,
with rare maxima still high. Long reader-only, input-release and bounded no-GC
controls separate publication from runtime pressure. Focused publication CPU
falls from 4.40 to 0.13 seconds across 100 updates. These are intermediate results. The active complete goal still includes
dirty metadata, numeric inverse integration, policy/maintenance paths, all patch
sizes and final 5M memory/Search acceptance.
