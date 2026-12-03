# Unchanged Upsert publication

Preparation now records whether any physical membership changes. Equality and
wildcard journals report finalized changed after-images, including small and
singleton postings. Ordered mutation retains its original block slice only
when memberships are unchanged; any real edit detaches that slice. Between
checks both bounds; CompareBy checks each operator and its wildcard. Shared
schema leaves are visited once.

An unobserved, unlimited batch whose final ID set, slots and physical memberships
are identical only updates writer-owned generation marks. It takes no Search
write lock and does not replace the search representation, ID table or postings.
The writer mutex still serializes the operation with Upsert and Sync. Search
never reads those marks. A later Sync retains the marked IDs normally.

Missing-ID deletions are harmless. Deleting and reinserting an existing ID in
one batch can allocate a new slot and therefore uses ordinary publication.
Any ID insertion/deletion or changed posting uses the existing atomic path.
Validation always runs first. No original constraints are retained to compare
batches: equivalence is determined from each rule's projected memberships.

Large fingerprint checksums are deferred until preparation identifies a real
change. Pure unchanged batches need neither those hashes nor compilation.
Structural-only updates and inspected updates still prepare source hashes
outside the Search lock before compiling. Changed after-images are also hashed
outside the lock, as in the previous checkpoint.

Inspect roots deliberately retain publication even for unchanged inputs, to
preserve immutable snapshots and runtime counter rebinding. MemoryLimit roots
also remain on their coarse fitting path. This checkpoint does not complete
incremental metadata or inverse-column attachment, and makes no lock-duration
claim for Sync, slot renaming or policy maintenance.

Tests hold a Search read lock across an unchanged Upsert and require that the
operation complete before releasing the lock. All native rule families cover
multi-constraint IDs, wildcard memberships, absent deletions, duplicate IDs and
generation overflow. Subsequent Sync calls check retention and removal. Dirty
batches are compared with an independent full build; inspected count changes
and existing randomized, policy, concurrency and rollback controls remain gates.

Validation on M1 Max, Go1.27.3: full go test ./... and go test -race ./...
passed. Full coverage measured 63/63 changed executable lines covered; a
separate added large-posting no-checksum control also passed under race.
golangci-lint 2.12.2 using Go1.26 reported zero issues. [Production-shaped measurements](unchanged-upsert-evidence.md) cover all three
unchanged batch sizes, real-change rechecks, idle Search and memory controls.
The full integrated acceptance gates remain open.
