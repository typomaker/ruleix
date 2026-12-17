# Building and replacing indexes

Define a rule tree once. `ruleix.New[C, ID](rule)` returns a reusable
`*Schema[C, ID]`. Choose a comparable ID type. A nil rule panics.

| Input | Entry point |
| --- | --- |
| Parallel slices | `schema.Build(ruleix.Zip(rows, ids))` |
| One iterator | `schema.Build(entries)` with a non-nil `iter.Seq2[C, ID]` |
| A stream with its own errors or multiple destinations | `schema.NewBuilder()`, then `Add` and `Build` |

Schema.Build consumes the iterator once and stops on the first Add error.
Zip requires equal lengths. Empty input produces a valid empty index.
See [one stream, two builders](../../examples/split_build).

## Stream lifecycle

1. Create a fresh builder for each index. Do not copy or concurrently use it.
2. Check every Add error. Validation identifies the zero-based entry.
3. Check the source's final error before Build. Discard unfinished builders
   on source failure so partial data cannot replace a live index.
4. Check Build's error before publishing. The first failure persists.
   After success, both Add and Build reject further calls.

`WithSizeHint(n)` counts calls to Add, including repeated IDs and wildcards.
It affects reservations for this build only. Zero uses the schema forecast.
Negative counts and nil options surface on the first Add or Build. For valid
options the last count wins. Successful builds, including empty ones, update
[forecasts](../build-and-local-lookup.md#build-sizing). They grow immediately
and shrink gradually.

## Refreshing a live index

Serialize access to a shared schema, including finalization. Builders may be
interleaved. Build the replacement while readers use the old immutable index.
After success, publish the new pointer under a lock or with an atomic pointer.
On failure, keep serving the previous index. Budget for both generations while
readers finish. Incremental construction does not update a published index.

See [migration from v0.10.x](../releases/release-0.11.0.md).
