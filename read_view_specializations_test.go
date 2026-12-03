package ruleix

import (
	"cmp"
	"testing"
)

func TestCapturedReadViewKeepsObservedAliasedAndLossyGraphs(t *testing.T) {
	var first, second, exclusion, root Inspector
	equality := Include(syncA)
	cases := []struct {
		name       string
		schema     Rule[syncConstraint]
		count      int
		complement bool
	}{
		{"strict complements", All(Include(syncA), Include(syncB)), 128, true},
		{"small bounds", All(Include(syncB), Between(syncA, syncB, cmp.Compare[int])), 320, false},
		{"observed physical aliases", All(Inspect(&first, equality), Inspect(&second, equality), Include(syncB)), 128, false},
		{"observed exclusion", All(Include(syncB), Inspect(&exclusion, Exclude(syncA))), 128, false},
		{"observed root", Inspect(&root, All(Include(syncA), Include(syncB))), 128, false},
		{"lossy equality", Lossy(Include(syncA), MemoryLimit(4096)), 320, false},
		{"lossy ordered", Lossy(GreaterOrEqual(syncA, cmp.Compare[int]), MemoryLimit(4096)), 320, false},
		{"lossy bounds", Lossy(Between(syncA, syncB, cmp.Compare[int]), MemoryLimit(8192)), 320, false},
		{"lossy comparator", Lossy(CompareBy(syncA, syncOp, cmp.Compare[int]), MemoryLimit(8192)), 320, false},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			checkPinnedReadView(t, test.schema, test.count, test.complement)
		})
	}
}
