# Ordered inverse selection

Exact small Upsert preparation now resolves old ordered memberships through the
existing numeric inverse columns. Each removed slot yields stable posting
handles; the writer directory maps each handle to its current flat offset and
block/item position. The selector checks the live handle binding, block span
and native slot membership before accepting it. It stores a temporary two-word
item mask per touched block and counts distinct (slot, posting) memberships.
The masks remain local to one preparation and add no retained Index fields.

The count replaces the full ordered membership scan in unchanged detection.
Repeated incoming constraints are deduplicated as before; two IDs sharing one
posting still count as two memberships. Changed preparation skips old bitmap
intersection probes for unaffected blocks/items. Existing header copying,
additions, splitting, coalescing and aggregate set differences keep their paths.
This does not yet remove all block-header or publication metadata traversal.

Standalone ordered rules use their node component. Between selects its from
and until components separately, and CompareBy selects each operator component.
Wildcards continue to use their existing bitmap mutation path. Nil indexes and
empty components have zero concrete memberships. Bootstrap, missing/invalid
acceleration and MemoryLimit/precision fitting retain native traversal. An
invalid cache is evicted/rebuilt through the existing writer maintenance rules;
logical posting directories remain authoritative and are never silently repaired
from potentially stale inverse data.

Exact publication also retains the successful posting-directory preflight
plan and applies it once after Search compilation, instead of matching all
keys again under the Search lock. Exact compilation changes payload bindings
and runtime wrappers while preserving native logical key positions. Fitting
or slot renaming invalidates that eligibility and uses final coarse rebinding.
Plans remain transaction-local; capacity errors still occur before ID or
generation publication. Sync retains its explicit maintenance path.

Tests compare selected and native traversal, including duplicate constraints,
shared postings, wildcard-only IDs, packed Between boundaries, key movement,
deletion, coalescing and undo. Fault injection covers missing components,
invalid handle/position bindings and native membership mismatch. The ordinary
full-family independent model, rollback, concurrent Search and Sync checks
remain required. Full functional tests pass (root 14.699s), full race passes (161.367s), lint
reports zero issues and combined changed executable-line coverage is 138/144
(95.83%). The uncovered lines are a native control wrapper and defensive
unreachable/invalid-state branches. Search-tail attribution and the writer
handoff follow-up are documented in search-writer-delay-trace.md. No standalone
ordered-selection speedup is inferred from that separate handoff comparison.
The complete dirty-publication redesign and broad Search gates remain active.
