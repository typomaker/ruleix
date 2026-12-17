# Searching and reusing buffers

For a single query, use a slice of length one. For related searches, pass
the complete batch to share work within a call. Run
`go run ./examples/batch_search` to see repeated regions in one request.

```go
found := make([][]string, len(conditions))
if index.Search(conditions, found) {
	for i, ids := range found {
		fmt.Println(i, ids)
	}
}
```

Search appends to each destination. It processes the entire batch, even
after a hit. It returns true if any new match was appended. An empty batch
or a complete miss returns false even with prefilled buffers. IDs are unique
within one condition's additions and ordered by first insertion. Repeating a
call without clearing the results can append the same ID twice.

## Buffer ownership

- Supply exactly one destination per condition. A mismatch panics before
  any mutation. A nil inner slice is fine.
- For a new request reset each inner slice with `found[i] = found[i][:0]`.
  Copy any results that must survive reuse.
- Use independent backing arrays for each output, disjoint from inputs.
  Keep inputs unchanged during Search. Concurrent calls need separate outputs.
- Make getters and comparators deterministic and safe for concurrent calls.
  A comparator must define a transitive total order, such as `cmp.Compare[int]`.
  Call order and invocation counts depend on the execution plan.

Each nonempty request owns a private cache context. No caller cleanup is needed.
See [execution](../search-batch.md) and [migration](../batch-api-migration.md).
