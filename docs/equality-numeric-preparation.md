# Numeric equality preparation

Attached inverse columns select native equality offsets for old replaced or
deleted slots. For Include and Exclude, preparation now constructs the journal
from these offsets and resolves only incoming keys through the native map.
It does not scan the native key map when every old posting survives.

The temporary journal holds before/after sets and numeric offsets. Old keys
absent from the incoming batch are deliberately unknown; their zero value must
never be used to look up incoming IDs. Incoming memberships are merged by
existing offset. Unchanged memberships still skip publication and mark their
IDs for the current generation. No permanent duplicate-key dictionary or raw
constraint storage is introduced.

Without erasure, existing offsets remain stable: publication writes their
after-images and appends new keys. Rollback removes only newly inserted keys
and restores original sets by offset. Deleting appended tail entries does not
move original sets, including map-to-inline conversion. If any old posting
becomes empty, preparation falls back to resolving selected keys for native
packing and the existing key-based rollback journal. That fallback still scans
the native key map outside the Search write lock.

All after-images remain private until common RWMutex publication. Writer
serialization protects the source while preparation runs. Search behavior,
whole-batch visibility, fitting rollback, dictionary handles and ownership
rules are unchanged. The optimization concerns equality preparation only;
ordered selection, handle-directory maintenance and global compilation remain
unfinished parts of the active goal.

Focused tests cover surviving old keys, zero-valued incoming keys, merging an
incoming key with its selected offset, unchanged membership, appended keys,
rollback, inline and mapped dictionaries, and last-member erasure fallback.
The internal `BenchmarkSelectedEqualityPreparation` isolates one old-ID
removal from a two-member posting at 1K, 100K and 1M distinct keys. Both
revisions use identical input and benchmark source, M1 Max, Go1.27.3,
GOMAXPROCS=1, -benchtime=200ms, three interleaved pairs. Preparation performs
no publication and measures no Search latency.

| Distinct keys | Before ns/op | After ns/op | Before/after B/op | Before/after allocs/op |
| --- | ---: | ---: | ---: | ---: |
| 1,000 | 10,501 | 216.0 | 192 / 136 | 5 / 3 |
| 100,000 | 840,842 | 226.6 | 192 / 136 | 5 / 3 |
| 1,000,000 | 10,283,413 | 209.2 | 192 / 136 | 5 / 3 |

Before is 0842cdcd49597d51245337ab78135edc1ae8d06c; the candidate is that
revision plus numeric preparation. Exact production-source and binary hashes
are in [metadata](experiments/resource-updates/equality-numeric-metadata.json),
with [raw samples](experiments/resource-updates/equality-numeric.jsonl).
The benchmark isolates a key-map scan; its speedup must not be extrapolated
to the complete production Upsert or mutex hold duration.

Full tests pass (root 13.809s), full race passes (root 177.809s before the
mechanical rollback-helper extraction), final changed executable-line coverage
is 64/64, and golangci-lint 2.12.2 with Go1.26 reports zero issues. Focused race
checks cover the final helper extraction before committing. Whole-goal Search
and memory acceptance remain open.
