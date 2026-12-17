# Lossy index design

## Goal and correctness contract

Ruleix trades preselection precision for bounded accounted storage.
For the same stored rules and query, let `matches` be the result
of the exact index and `result` the result of a lossy index:

```text
exact: result = matches
lossy: result ⊇ matches
```

A lossy index may return false positives, which a caller can validate with an
exact downstream check. It must never return false negatives.

A bounded rule starts exact. It only coarsens under pressure. The final
accounted generation must fit the hard limit.

### Streaming quantization contract

The following level model applies to equality. Ordered indexes instead
merge adjacent comparator keys, as described below.

Level 0 is the identity function for every key. For level `N`, insertion and
search both compute `quantize(exactKey, N)`. A rebuild computes the next key
only from the currently stored key. Levels must be nested, so for every exact
key the following equality holds:

```text
quantize(quantize(exactKey, N), N+1) = quantize(exactKey, N+1)
```

Here the left-hand outer operation is the incremental `N -> N+1` transform,
not a request for the discarded exact value. A successful transition replaces
the entire generation and releases every reference to the previous generation.
The number of distinct physical keys cannot increase. Insert, rebuild, and
search use the same level definition; input order cannot change the resulting
key classes.

Equality stores its integer precision level. Ordered precision has no level:
the current set of ordered keys is the complete state. Posting containers,
indexes, matcher logic, range execution, routing, aggregates, and Local caches
are the Exact implementations. Lossy introduces no parallel search node.

Identity/exact and compressed representations are states of the same build
algorithm. Selection, lookup, planning, result caching, and validation must not
branch on `RuleMode` or add Lossy-only checks. A key transformer at the identity
level returns the original physical key unchanged; coarser levels apply another
state of that same transformer before the shared index and executor paths.

At each fixed checkpoint, accounted usage is compared with the saturating soft
target `MemoryLimit + MemoryLimit/4`. While usage exceeds that target, the
aggregate selector evaluates one atomic transition for every eligible rule,
chooses the smallest deterministic retained-byte release, performs it, and
repeats. Zero-release steps may expose a useful coarser successor. Ties are broken
deterministically by schema order after current usage. The hard `MemoryLimit`
applies to the final retained published generations. Independent transient
memory required to construct a checked replacement is tracked separately and
is not reported as retained usage.

A terminal generation can collapse all concrete keys into one posting.
There is no separate universal fallback. If the terminal generations exceed
a hard cap, Build fails without publishing.

### Mutable generation state

The build-only `lossyBuildState` owns exactly one mutable posting generation,
its current level, and deterministic retained accounting. Insert and search
keys use the same current-level transformation. A downgrade builds a complete,
independent candidate generation, merges colliding postings, and checks its
accounting before a single assignment publishes it. A failed build leaves the
current level and generation unchanged; a successful build clears every old
map entry so the state retains no bitmap from the prior generation.

Candidate posting bytes are reported separately as transient rebuild memory.
They become the new retained accounting only when publication succeeds; no
transient allocation is included in the published retained total. Immutable
aggregates, routing, and other search metadata remain finalized after the last
streaming downgrade by the existing shared Exact publication path.

### Ordered adjacent-key rebuild

Every ordered type—numeric, `time.Time`, or an arbitrary stable total-order
comparator—uses the same `orderedIndex[V]`. There is no numeric grid, quantizer,
transformer, or precision counter. A pressure transition merges exactly one
adjacent pair with minimum union cardinality; input posting footprint and then
position break ties. `Greater*` stores the merged posting under the lower key;
`Less*` stores it under the upper key.
Consequently the ordinary Exact range walk over the raw query remains a
conservative superset for strict and inclusive operators.

The index records only whether its current postings have been merged. This is
a structural property, not a Lossy mode or generation number. While streaming
Build continues, an internal late value joins the nearest outward current key;
a value beyond an open edge remains a new extreme. Before an insertion splits
a block, a shared aggregate/posting bitmap is detached so the structural
change cannot clear IDs retained from an earlier generation.

`Between` owns two ordinary ordered indexes and pressure rebuilds one complete
side at a time. `CompareBy` owns one ordinary index for each operator and
rebuilds one operator at a time. Range operators use the same raw-query walk;
`EQ` uses exact lookup before any merge and ceiling lookup afterward. There are
no per-side levels, quantizer arrays, boundary arrays, observed-domain fields,
or quantized runtime/search wrappers.

No compatibility planner remains. `Between` and `CompareBy` enter the same single-current-generation streaming state as standalone leaves and derive
only the next complete side/operator generation when pressure requests it.
Late inserts are transformed immediately at the selected per-side or
per-operator level. Missing values, duplicates, strict/inclusive operators,
repeated downgrades and hard accounting are covered by the differential gate.
Every pair returns control to aggregate planning so another filter may be chosen.

## Public API

Use Lossy to decorate an existing `Rule[T]`:

```go
ruleix.Lossy(
	ruleix.Include(...),
	ruleix.MemoryLimit(20<<20),
)
```

The same policy applies to `Include`, ordered comparisons, `Between`, and
`CompareBy`. It composes with independently budgeted children of `All`, and one
policy may also bound an entire `All`. Keep `Exclude` and `WithinRadiusBy` outside the bounded subtree.
See [supported compositions](guides/lossy.md).

The public configuration contains only `MemoryLimit(bytes)`; approximation
quality does not override the hard retained-memory contract.

`LossyOption` is sealed so configuration can grow without accepting arbitrary
third-party implementations. `Lossy` panics when `rule` is nil, consistently
with `New` and `Inspect`. The builder checks policies before reading entries.
Setup errors surface on the first Add or Build.

Exactly one `MemoryLimit` option is required per wrapper. A missing or
repeated option, a zero budget, or an option value that overflows an internal
size calculation makes `Build` fail. `uint64` avoids architecture-dependent
meaning at the API boundary; converting it to `int` is a checked build-time
operation. There is no implicit default and values are bytes, not MiB units.

### Budget contract

`MemoryLimit` is a hard upper bound for accounted memory retained exclusively
by the decorated rule's selected search representation after a successful
`Build`.
It includes its posting containers, value keys or physical keys, lookup tables, and
strategy metadata. It excludes the builder's transient analysis state, the
index's external-ID table, bitmap pool state, the rule's getter/comparator,
and structural overhead belonging to an enclosing `All`.

Shared immutable storage is charged once to its owning decorated rule. The
initial implementation must not share budgeted storage across independently
budgeted decorators: doing so would make either inspector's accounting depend
on whether the other decorator exists. Allocator overhead is deliberately not
inferred from the live Go heap. The accounted retained byte count must not
exceed the budget.

### Stable memory accounting

`InspectorSnapshot` exposes the selected representation through:

```go
MemoryUsage() (uint64, bool)
MemoryLimit() (uint64, bool)
```

Both values are bytes. `MemoryLimit` is the maximum available to that subtree
after accounting for its local configuration, every ancestor cap, and the
selected representations of its siblings. `MemoryUsage` is the selected
subtree's deterministic Ruleix accounting
value, not a sample from `runtime.MemStats`, a heap profile, or an estimate
derived from the Go allocator. Given the same input, policy, and selected
strategy, it must be identical across repeated builds, supported architectures,
Go versions, and unrelated process activity.

Every representation must define its accounting formula beside its
implementation. The common rules are:

- canonical key and value encodings contribute their encoded byte lengths;
- Roaring postings contribute their portable serialized sizes;
- fixed strategy metadata and logical table slots use explicitly versioned,
  architecture-independent byte charges;
- logical lengths are counted, while Go object headers, pointer widths, map
  implementation details, slice capacity slack, allocator size classes, and
  garbage-collector metadata are not.

Analysis and planning compute the same formula later reported by
`MemoryUsage`; materialization must verify it before publishing the index. A
strategy or accounting-formula change may change the reported usage and must
be recorded as an observable release change. It does not change what one byte
means or make results dependent on the runtime allocator.

This is a stable representation budget, not a promise that a heap profile will
attribute exactly that many physical bytes to the rule. Peak build memory and
actual process heap remain benchmark metrics reported separately. The explicit
model makes the build decision reproducible and lets callers compare usage to
the configured limit without allocator noise.

The policy retains the exact current generation whenever its accounted size
fits. Otherwise it repeatedly rebuilds one complete leaf generation through
its next nested level until the published state fits. `Lossy` therefore
never forces approximation and does not promise that every positive budget is
usable.

Build planning is one-pass streaming and follows the current-generation
checkpoint algorithm defined above. The final accounting pass fails rather
than publish an index above the hard retained `MemoryLimit`; neither the soft
target nor `MemoryLimit` is a Go heap or RSS guarantee.

`Build` fails, without publishing an index or a new inspector snapshot, when:

- no supported strategy fits the budget, including its minimum viable
  metadata, without risking a false negative;
- canonical encoding rejects an input value, or an accounting calculation
  overflows;
- the policy is invalid, including a missing, duplicate, or zero memory limit;
- the sum of minimum viable child representations cannot fit an applicable
  composite policy budget.

The error identifies the decorated operator and the reason, but strategy names
and minimum byte counts are diagnostic rather than stable strings. A failed
rebuild leaves the previous immutable index and latest successful `Inspect`
snapshot unchanged, matching the existing builder lifecycle.

Every built-in equality and ordered leaf has a conservative terminal
representation. Equality uses rounded hashing for built-in and named scalars,
fixed-byte arrays such as UUIDs, recursive arrays, comparable structs, complex
values, pointer and channel identity, and `time.Time`. A type for which no safe
allocation-free semantic codec can be compiled fails `Build` with a typed
codec error instead of silently selecting a complete ID set. Ordered comparisons use the same comparator-ordered index for all types.

`Between` uses two comparator-physical key indexes inside one
fused rule. A stored lower bound is rounded toward the physical key minimum and a
stored upper bound toward the physical key maximum, so an approximate interval only
expands. `CompareBy` builds comparator physical keys independently for `EQ`, `LT`,
`LTE`, `GT`, and `GTE`, then unions the operator ranges matching the query.
Both terminal levels retain the exact-or-superset contract without the former
complete-leaf universal fallback. Custom rule implementations cannot occur
because `Rule` is sealed.

### Publication and nested budgets

The static representation planner and all of its production state have been
removed: there are no leaf ladders, prebuilt future candidates, capacity-driven
pairwise merges, universal-tail wrappers, or separate universal rule type.
Initial policy materialization publishes accounted exact leaves inside the
same adaptive wrapper used by later checkpoints. The hard-limit pass advances
the live generation with the deterministic release selector; ordered leaves
reach one key only by repeatedly merging adjacent keys.

`Inspect.Strategy` is always the common physical family. Exact leaves expose
no granularity; lossy leaves report the number of currently published rounded
keys, and `DistinctValueCount` for ordered lossy leaves describes that same
published generation. Memory details and nested effective limits are refreshed
after final fitting. Equality planning refuses to borrow a singleton/small
posting as a bitmap, preventing the empty-candidate false negative exposed by
the aggregate regression fixture. Floating-point ordered rules merge adjacent
comparator keys, so NaN follows the supplied stable total order.

No search-time reflection is used. Composite equality accounting reflects over
keys only during `Build` and charges architecture-independent logical scalar,
array, struct, and string sizes. Hashing and ordered boundary lookup on the
published index use specialized functions, Go comparators, and binary search.

Independently budgeted children of `All` are valid and each owns its entire
limit. One `Lossy` around `All` owns the combined accounted storage of all leaf
representations; structural `All` overhead remains excluded. Nested `Lossy`
decorators form a hierarchy of hard caps. Planning applies descendant caps
bottom-up and then lets an ancestor advance any leaf in its subtree to a
coarser discrete representation. An ancestor can therefore force a nested
policy below its configured limit, but cannot relax that limit. Direct nesting
uses the smaller cap regardless of order; sibling policies retain independent
local caps while also contributing to their ancestor's accounted total.
Ordinary nested `All` nodes flatten only within the nearest policy boundary.
If a subtree's minimum viable total exceeds its cap, `Build` fails with the
policy path. `Inspect` boundaries remain attached to their corresponding
subtrees and never report accounted usage above the applicable cap.
Missing, repeated, zero, or otherwise malformed options in a nested policy are
validated before entries are consumed and report the same stable policy path;
tests and callers should rely on that path and error category rather than an
unstable representation byte total.

At each checkpoint the [selector](../lossy.go) compares the next available
transition per leaf. It prefers the smallest release of accounted bytes,
then higher current usage and finally earlier schema order. Even a step
that releases zero bytes can enable a subsequent reduction. Each iteration
updates one leaf and recomputes usage. The final pass enforces the hard cap.

Every `Build` plans only from its current input and publishes a new immutable
index. Adding data or changing a schema affects the next build; published
indexes never replan in place, and concurrent `Index.Search` remains lock-free.

## Compiled equality codecs

Equality level 0 indexes the comparable `V` directly. Build may compile codecs
for scalar and comparable composite types; interfaces whose dynamic values
would require search-time reflection are rejected. The first pressure step
replaces that generation with rounded `uint64` hashes, and later steps operate
only on those hashes. Detailed performance evidence and rejected prototypes live
in `performance-history.md` and `optimization-decisions.md`.

See [key transitions](architecture/keys.md) for the current algorithm and
[historical alternatives](proposals/lossy-alternatives.md) for earlier proposals.

## Composition

Lossy is an orthogonal rule policy, so independently budgeted children should
compose normally:

```go
ruleix.All(
	ruleix.Include(region),
	ruleix.Lossy(ruleix.Include(customerUUID), ruleix.MemoryLimit(20<<20)),
	ruleix.Lossy(ruleix.Between(...), ruleix.MemoryLimit(10<<20)),
)
```

If every child result is a superset of its exact result, intersecting those
child results remains a superset of the exact conjunction.
Nested policies use the same bottom-up hard caps and transition selector
described above.

## Diagnostics

Read the [Inspector snapshot](inspect-api.md) after a successful build.
Available details depend on the observed node.

- selected mode (`Exact` or `Lossy`);
- memory used and configured maximum;
- item and distinct-value counts;
- internal strategy and granularity;
- estimated false-positive rate, when meaningful and computable.

False-positive rate is an observable characteristic, not an initial tuning
parameter. `Inspect` must reveal the representation that planning actually
selected, including an exact representation when it fits the budget.
Diagnostics must not add work to the default search hot path.

Check the availability flag before using FalsePositiveRate. To measure
actual false positives, compare the returned IDs with exact results for
the same workload.

## Verification

Compare exact and bounded results on the same inputs. Include missing values,
repeated IDs, strict boundaries and nested budgets. Check for omitted matches
before measuring candidate quality, memory, latency or allocations.
See the [historical verification runs](archive/lossy-verification.md).
