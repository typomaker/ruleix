# Rollback to v0.10.1

On 2026-12-04 the owner explicitly abandoned the progressive index replacement
experiment and requested returning to the latest release. The active source,
module files, tests and original documentation are restored to v0.10.1,
peeled commit a859f9d15e8ff98575d0e7ae4bb2c77fb46491c4.

The released iterator Build API is restored. The experimental empty Build,
Upsert and Sync API and their implementation are removed from active code.

The matched 5M-to-2M-ID comparison did not meet the intended full-refresh memory
and total-time goals: release rebuild2.71s versus complete Upsert+Sync7.86s,
collected state above the common input100MB versus230MB. Search improved,
but that did not satisfy the owner's memory objective. This rollback follows
the owner's explicit decision; it does not claim that every possible
incremental implementation has been conclusively rejected.

## Recovery and unrelated work

Experimental history and comparison evidence remain on the backup branch
`codex/backup-incremental-index-20261204`, pointing to41d719ea78ac6de9bdad990a41c9ca30b42572bc.
For example:

```sh
git show codex/backup-incremental-index-20261204:docs/release-sync-comparison.md
```

The 59 pre-existing staged Roaring changes are excluded from the rollback
commit. Added files retain their exact blobs. The two shared-document changes
are transplanted onto the release text without bringing back incremental-index
documentation. Original patch, file contents and index tree are also preserved
under `.git/codex-backups/rollback-v0.10.1-20261204-41d719ea/` and
`refs/codex/backups/rollback-v0.10.1-20261204-index`.

Production Go/module files match the release byte for byte. Fresh
`go test -count=1 ./...` passes all packages (root10.180s); cached tests also
pass. Both staged and unstaged diff checks pass. Recovery refs and all59
transplanted staged files are verified. No history is force-reset or rewritten;
main receives an explicit rollback commit.
