# Inspecting a rule

Place Inspect around the node whose build decision you want to understand.
For example, given the [bounded customer rule](lossy.md):

```go
var customer ruleix.Inspector
observed := ruleix.Inspect(&customer, bounded)
index, err := ruleix.New[Constraint, string](observed).Build(entries)
if err != nil {
	return err
}
snapshot := customer.Snapshot()
if snapshot.Bound() {
	fmt.Println(snapshot.Mode(), snapshot.Strategy())
	if used, ok := snapshot.MemoryUsage(); ok {
		fmt.Println("accounted bytes", used)
	}
}
```

Use a separate inspector for each observed node. Read the snapshot after a
successful build. Mode tells you whether precision changed. Strategy names
the physical representation. Check each availability flag before interpreting
a metric. Unavailable data and a measured zero have different meanings.

Runtime counters sample private contexts and update after Search returns.
A short run can show zero sampled events even when queries matched. Use
application counters for exact traffic totals. See the
[API and sampling contract](../inspect-api.md).
