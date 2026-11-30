# Rule logic test coverage audit

Audit date: 2026-11-30. Reviewed revision:
`a859f9d15e8ff98575d0e7ae4bb2c77fb46491c4`.

## Result

All nine exact public rule constructors have tests that reject extra results,
using complete expected ID lists or independently computed scanning results.
This is evidence for the tested cases, not proof over all possible inputs.
`Lossy` explicitly permits false positives; its safety contract is preservation
of every exact match. `Inspect` must preserve the wrapped rule's semantics.
No production code or tests were changed for this audit.

## Exact rule coverage

Each full `require.Equal(want, got)` assertion rejects extra IDs, missing IDs,
duplicates and incorrect order.

| Constructor | Tests rejecting extra matches | Cases |
| --- | --- | --- |
| `Include` | `TestGetterRulesDistinguishPresentZeroFromAbsent` in [rule_logic_edge_test.go](../rule_logic_edge_test.go); `TestBuildKeepsUnaryEqualityOnIntegerKeys`, `TestBuildKeepsBinaryEqualityOnIntegerKeys`, `TestBuildKeepsTernaryEqualityOnIntegerKeys`, `TestBuildKeepsQuaternaryEqualityOnIntegerKeys` in [wildcard_optimization_test.go](../wildcard_optimization_test.go) | Exact and different keys, missing key/query, stored wildcard, zero versus absent; selected cases also check local execution. |
| `Exclude` | `TestExcludeMatchesScanningReference`, `TestExcludeDistinguishesPresentZeroFromAbsent` in [rule_logic_edge_test.go](../rule_logic_edge_test.go) | Independent scan over 257 rows and queries -10 through 10; missing query and repeated-ID exclusion also checked in [wildcard_test.go](../wildcard_test.go) and [ruleix_test.go](../ruleix_test.go). |
| `Greater` | `TestOrderedRulesHonorStrictness/Greater` in [wildcard_test.go](../wildcard_test.go) | Below/equal/above values, strict equality rejection, stored wildcard, missing query; zero versus absent in rule logic edge tests. |
| `GreaterOrEqual` | `TestOrderedRulesHonorStrictness/GreaterOrEqual` in [wildcard_test.go](../wildcard_test.go) | Inclusive equality, wrong-side rejection, wildcard, missing query, zero versus absent. |
| `Less` | `TestOrderedRulesHonorStrictness/Less` in [wildcard_test.go](../wildcard_test.go) | Below/equal/above values, strict equality rejection, wildcard, missing query, zero versus absent. |
| `LessOrEqual` | `TestOrderedRulesHonorStrictness/LessOrEqual` in [wildcard_test.go](../wildcard_test.go) | Inclusive equality, wrong-side rejection, wildcard, missing query, zero versus absent. |
| `CompareBy` | `TestCompareByAllOperators` in [ruleix_test.go](../ruleix_test.go); `TestCompareByMatchesScanningReferenceAcrossBlocks` in [range_aggregate_test.go](../range_aggregate_test.go) | Five operators, equality boundaries, ignored query operator; independent predicate scan over 2,000 rows. Wildcard/missing query and invalid/missing stored operator have focused tests. |
| `Between` | `TestBetweenMatchesScanningReferenceAcrossBlocks`, `TestBetweenSelectiveBoundPreservesWildcards`, `TestBetweenEvaluatesInvertedIntervalsByIndependentBounds` in [range_aggregate_test.go](../range_aggregate_test.go) | Independent scan over 1,500 intervals, inclusive bounds, each missing query bound, stored wildcard bounds, inverted intervals and repeated IDs. |
| `All` | `TestAllFiltersCandidatesThroughBetween` in [range_aggregate_test.go](../range_aggregate_test.go); `TestIndexSearchMaterializesUnderestimatedWideAllChildren` in [all_rule_test.go](../all_rule_test.go); `TestEmptyAllMatchesEveryStoredID` in [rule_logic_edge_test.go](../rule_logic_edge_test.go) | Independent scan for equality AND interval; empty AND identity, wide execution, nesting, exclusions and wildcard children have focused tests. |

Ordered comparisons use the query as the left operand: `Greater` means
`query > stored`. `Between` requires coverage by stored bounds, not overlap.

## Public API and reference independence

The sole production search API is `Index.Search([]C, [][]ID) bool`, checked by
[api_surface_test.go](../api_surface_test.go). `SearchOne` and `TestLocal` are
test-only bridges in [legacy_search_test.go](../legacy_search_test.go). The
semantic tests above mostly use these bridges.

[search_batch_test.go](../search_batch_test.go) compares all eight internal
strategies and public `Search` with complete local-kernel results. Fixtures
cover nested `All`, `Include`, `Between`, exclusions, wildcards, repeated IDs,
empty results, custom comparators, root fallback and batch lengths up to 300.
[search_bool_test.go](../search_bool_test.go) checks exact public outputs,
append behavior and processing all conditions after a hit. Selected tests in
[batch_short_test.go](../batch_short_test.go) scan inputs for expected results.

`TestAllAdaptiveExecutorMatchesMaterializeAllOracle` and its fuzz target in
[all_shadow_comparison_test.go](../all_shadow_comparison_test.go) compare
adaptive AND execution with recursive bitmap materialization, including
nested inspection and cold/warm local execution. Leaf predicates and exclusion
code are shared with production. This checks execution equivalence, not an
independent semantic oracle for every rule. Batch-versus-local comparisons
also cannot expose a defect shared by both paths.

## Wrappers and repeated IDs

`TestLossyExactDifferentialEverySupportedRule` in
[lossy_exact_differential_test.go](../lossy_exact_differential_test.go) covers
`Include`, all four ordered constructors, `Between`, `CompareBy`, and `All`,
including streaming pressure and cold/warm local execution. It asserts exact
results are a subset of lossy results. Extra IDs are allowed by the contract in
[lossy.go](../lossy.go). `Exclude` is exact-only. The separate identity-quantizer
matrix asserts equality but does not prove precision for real quantization.

`TestInspectIsTransparentAndReportsCompiledStrategy` in
[inspect_test.go](../inspect_test.go) compares wrapped and plain results.
`TestSearchBatchObservedLocalFallback` checks public inspected fallback.

Repeated external IDs aggregate constraints by predicate.
`TestBetweenPreservesIndependentBoundsForRepeatedID` explicitly expects two
different rows with one ID to satisfy opposite interval bounds. This may look
like an extra match under a per-row interpretation, but the test requires it.
Any matching forbidden constraint excludes its ID, even if another row matches;
this also has regression coverage.

## Remaining limitations

- No single independent semantic matrix checks every constructor through public
  `Search` across batch sizes and missing-value combinations. Existing coverage
  combines focused exact tests with implementation-to-implementation comparisons.
- Standalone ordered constructors have boundary truth tables, narrower than the
  large independent scanning tests for `CompareBy` and `Between`.
  `TestAllFiltersCandidatesThroughOrderedRule` checks only returned IDs and
  would accept an empty result; other exact tests provide positive evidence.
- The All fuzz oracle shares leaf code. Ordinary `go test` runs seed cases,
  not extended fuzzing. No extended fuzz campaign or race run was performed.
- Production-dump tests require `RULEIX_PRODUCTION_DUMP`; both were skipped.
  Their existence does not establish correctness on production data in this run.
- Active lossy modes have no absence-of-false-positives guarantee.

## Verification

Environment: Go 1.27.3, darwin/arm64. Existing unrelated staged changes were
left untouched. No new statement coverage percentage was measured; that
percentage cannot establish semantic precision.

```text
go test -count=1 ./...
```

Passed: root package (8.901s), `examples/between_and_gt` (2.175s),
`examples/local_search` (3.064s), `examples/multiple_columns` (2.654s).

```text
go test -count=1 -v -run '^(TestProductionDumpLocalMatchesIndex|TestProductionBatchMatchesLocal)$' .
```

Both tests explicitly reported SKIP because `RULEIX_PRODUCTION_DUMP` was unset.
The command passed; this is not a production-dump correctness result.
