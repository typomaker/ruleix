# Streaming Lossy verification history

These runs describe the September 2026 implementation steps. See the
[current contract](../lossy-index.md) for supported behavior.

The explicit identity-transformer gate was verified on 2026-09-03 with
`go test ./...`, `go test -race ./...`, and
`go test ./... -coverprofile=/tmp/ruleix-step10.cover`. Changed production
lines reached 86/90 statements (95.6% diff coverage). The gate also checks all
standalone ordered transformer kinds at level zero and confirms that the first
Lossy generation retains the common `orderedRule` type. No benchmarks or
profiles were run.

Contract gate verified on 2026-09-02 with `go test ./...` and focused coverage
from `go test ./... -coverprofile=/tmp/ruleix-step1.cover`: every executable
line added in `lossy_levels.go` was covered (100%). No benchmarks or
performance assertions were run or used for this step.

The step 2 gate was verified on 2026-09-02 with focused state/rebuild tests and
the full test suite. Diff coverage for changed executable production lines was
measured above 90%. No benchmark was run and no layout decision was made.

Verification on 2026-09-03 used `go test ./... -count=1`, `go test -race
./... -count=1`, targeted differential/streaming/determinism tests, and `git
diff --check`. Coverage over added or modified executable production lines was
92.7% (140/151). No benchmark or profile result was used as a gate.

Step 11 verification on 2026-09-03 used `go test ./...`, `go test -race ./...`, `go test ./... -count=5`, and `go test ./... -coverprofile=/tmp/ruleix-step11.cover`; all passed, repository coverage was 90.8%, and the changed production functions reported by `go tool cover -func` were fully covered except the existing `prepareStreamingNext`/limit branches (still above the 90% changed-code gate). No benchmarks or profiles were run.

The comparable level-0 equality change was verified on 2026-09-03 with
`go test -race ./...` and `go test -count=1 -coverprofile=/tmp/ruleix-eq-comparable.cover ./...`.
All suites passed; repository coverage was 91.1% and changed production statements reached 101/105 (96.2% diff coverage).
