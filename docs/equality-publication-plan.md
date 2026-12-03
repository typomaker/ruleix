# Equality publication plan

Include and Exclude preparation now produces a typed transaction-local plan.
Each changed existing posting records its native physical set offset alongside
the existing before/after images. The writer mutex keeps those source offsets
stable while Search reads the old index. The plan retains offsets rather than
pointers into a slice that may be resized during publication.

Publication writes nonempty existing after-images directly at their prepared
offsets, before erasing empty keys. Tail packing then carries updated survivor
postings with their keys. New keys are inserted after erasure, so they cannot
invalidate the original offsets before the direct writes finish. Inline
compaction follows the same order. Only new keys need the normal dictionary
insertion path; existing replacements no longer repeat key lookups under the
Search write lock. Rollback retains the existing key-based restoration path.

The plan is used by native equality mutation, not retained as an additional
Index dictionary. It adds no persistent Index fields or reverse user-key copy.
The constructor still selects affected old postings through the existing
read-only dictionary walk. Numeric ID-to-posting membership integration and
incremental global metadata remain unfinished. No measured latency gain or
completed inverse attachment is claimed for this small publication change.

Packing tests compare native key membership with an independently updated
model, verify that preparing the plan leaves the index unchanged, and restore
the original memberships through rollback. Cases include changed tail
survivors, inline dictionaries, map-to-inline transitions, new keys, deleting
all old keys and capacity trimming. Existing full native, handle, alias,
MemoryLimit rollback and concurrent update controls remain required.

Validation on M1 Max, Go1.27.3: full tests pass (root 12.997s), full race
passes (root 164.197s), and coverage measures 46/46 changed executable lines.
The focused packing/rollback test passes after strengthening its offset
identity assertion. golangci-lint 2.12.2 using Go1.26 reports zero issues.
These checks validate this publication change; final integrated performance
and memory acceptance remain open.
