package ruleix

import (
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

type dispatchAuditValue struct {
	buyer, store, from, until int
	extra                     [7]int
	op                        Operator
	missing                   uint8
}

type dispatchAuditCase struct {
	name, kind, mode string
	rows             []dispatchAuditValue
	ids              []int
	queries          []dispatchAuditValue
}

func dispatchAuditSchema(kind string) Rule[dispatchAuditValue] {
	buyer := func(v dispatchAuditValue) (int, bool) { return v.buyer, v.missing&1 == 0 }
	store := func(v dispatchAuditValue) (int, bool) { return v.store, v.missing&2 == 0 }
	if kind == "native-eq" || kind == "native-gte" {
		return CompareBy(buyer, func(v dispatchAuditValue) (Operator, bool) { return v.op, true }, cmp.Compare[int])
	}
	rules := []Rule[dispatchAuditValue]{Include(buyer)}
	if kind == "excluded" {
		return All(rules[0], Exclude(store))
	}
	rules = append(rules, Include(store))
	if kind == "compact" || kind == "ordinary" {
		rules = append(rules, Between(
			func(v dispatchAuditValue) (int, bool) { return v.from, v.missing&4 == 0 },
			func(v dispatchAuditValue) (int, bool) { return v.until, v.missing&8 == 0 }, cmp.Compare[int]))
	}
	if kind == "nine" {
		for column := range 7 {
			rules = append(rules, Include(func(v dispatchAuditValue) (int, bool) { return v.extra[column], true }))
		}
	}
	return All(rules...)
}

func dispatchAuditCases() []dispatchAuditCase {
	var cases []dispatchAuditCase
	for _, spec := range []struct {
		name, kind, mode string
		buyers, slots    int
	}{
		{"eq-repeat", "eq", "repeat", 128, 1},
		{"eq-unique-miss", "eq", "unique", 128, 1},
		{"eq-wide-repeat", "eq", "repeat", 8, 32},
		{"eq-wide-unique", "eq", "unique", 8, 32},
		{"nine-repeat", "nine", "repeat", 128, 1},
		{"nine-unique-miss", "nine", "unique", 128, 1},
		{"compact-repeat", "compact", "repeat", 32, 8},
		{"compact-varied", "compact", "bounds", 32, 8},
		{"compact-unique", "compact", "boundary-unique", 32, 8},
		{"compact-empty", "compact", "range-empty", 32, 8},
		{"compact-unique-store-empty", "compact", "unique-store-empty", 256, 1},
		{"compact-unique-store-hit", "compact", "unique-store-hit", 256, 1},
		{"ordinary-repeat", "ordinary", "repeat", 32, 32},
		{"source-64", "compact", "repeat", 4, 64},
		{"source-65", "compact", "repeat", 4, 65},
		{"wildcard", "eq", "wildcard", 32, 8},
		{"first-missing", "compact", "first-missing", 32, 8},
		{"all-missing", "compact", "all-missing", 32, 8},
		{"group-growth", "compact", "growth", 4, 65},
		{"tiny-groups-empty", "compact", "groups-empty", 32, 32},
		{"tiny-groups-hit", "compact", "groups-hit", 32, 32},
		{"excluded", "excluded", "repeat", 32, 8},
		{"native-eq", "native-eq", "repeat", 1024, 1},
		{"native-wildcard", "native-eq", "wildcard", 1024, 1},
		{"native-gte-small", "native-gte", "small", 1024, 1},
		{"native-gte-repeat", "native-gte", "repeat", 1024, 1},
		{"native-gte-unique", "native-gte", "unique", 1024, 1},
	} {
		c := dispatchAuditCase{name: spec.name, kind: spec.kind, mode: spec.mode}
		c.rows, c.ids = dispatchAuditRows(spec.kind, spec.mode, spec.buyers, spec.slots)
		for i := range 100 {
			c.queries = append(c.queries, dispatchAuditQuery(spec.kind, spec.mode, spec.buyers, spec.slots, i))
		}
		cases = append(cases, c)
	}
	return cases
}

func dispatchAuditRows(kind, mode string, buyers, slots int) ([]dispatchAuditValue, []int) {
	var c dispatchAuditCase
	for i := range buyers * slots {
		row := dispatchAuditValue{buyer: i / slots, store: i, from: i % 11, until: 20 + i%13, op: OperatorEQ}
		for column := range row.extra {
			row.extra[column] = (i * (column + 1)) % 127
		}
		if mode == "growth" {
			row.buyer = 2
			if i == 0 {
				row.buyer = 0
			} else if i <= 65 {
				row.buyer = 1
			}
		}
		if kind == "ordinary" {
			row.from, row.until = 2*i, 2*i+20
		}
		if kind == "compact" || kind == "ordinary" || kind == "excluded" {
			row.store = i % 4
		}
		if kind == "native-gte" {
			row.op = OperatorGTE
		}
		if mode == "unique-store-empty" || mode == "unique-store-hit" {
			row.store = i
		}
		if mode == "wildcard" && i%17 == 0 {
			row.missing = 3
		}
		c.rows, c.ids = append(c.rows, row), append(c.ids, i*17+2)
	}
	return c.rows, c.ids
}

func dispatchAuditQuery(kind, mode string, buyers, slots, i int) dispatchAuditValue {
	q := dispatchAuditValue{from: 10, until: 10}
	if mode == "unique" {
		q.store = slots + i%100
	}
	if mode == "first-missing" && i == 0 || mode == "all-missing" {
		q.buyer = -1
	}
	if mode == "growth" && i != 0 {
		q.buyer = 1
	}
	if mode == "groups-hit" || mode == "groups-empty" {
		q.buyer = i % buyers
	}
	if mode == "groups-empty" {
		q.from, q.until = 200, 200
	}
	if mode == "unique-store-empty" || mode == "unique-store-hit" {
		q.store = 1 + i%100
	}
	if mode == "range-empty" || mode == "unique-store-empty" {
		q.from, q.until = 200, 200
	}
	if mode == "boundary-unique" {
		q.from, q.until = i%11, 20+(i/11)%13
	}
	if mode == "bounds" {
		q.from, q.until = 10+i%6, 10+i%6
	}
	if kind == "ordinary" {
		q.from, q.until = 40, 40
	}
	if kind == "native-eq" || kind == "native-gte" {
		q.buyer = 500 + i%7
		if mode == "unique" {
			q.buyer = 50 + (i*17)%900
		}
		if mode == "small" {
			q.buyer = 3 + i%3
		}
	}
	return q
}

func dispatchAuditMatches(kind string, q, row dispatchAuditValue) bool {
	buyer := row.missing&1 != 0 || q.missing&1 == 0 && q.buyer == row.buyer
	if kind == "native-gte" {
		return row.missing&1 != 0 || q.missing&1 == 0 && q.buyer >= row.buyer
	}
	if kind == "native-eq" {
		return buyer
	}
	if kind == "excluded" {
		return buyer && q.store != row.store
	}
	store := row.missing&2 != 0 || q.missing&2 == 0 && q.store == row.store
	if !buyer || !store {
		return false
	}
	if kind == "compact" || kind == "ordinary" {
		return (row.missing&4 != 0 || q.missing&4 == 0 && q.from >= row.from) &&
			(row.missing&8 != 0 || q.missing&8 == 0 && q.until <= row.until)
	}
	return kind != "nine" || q.extra == row.extra
}

func checkDispatchAudit(t testing.TB, c dispatchAuditCase, length int) *Index[dispatchAuditValue, int] {
	t.Helper()
	index, err := New[dispatchAuditValue, int](dispatchAuditSchema(c.kind)).Build(Zip(c.rows, c.ids))
	require.NoError(t, err)
	found, want := make([][]int, length), make([][]int, length)
	anyMatch := false
	for i, q := range c.queries[:length] {
		found[i], want[i] = []int{-7}, []int{-7}
		for j, row := range c.rows {
			if dispatchAuditMatches(c.kind, q, row) {
				want[i] = append(want[i], c.ids[j])
				anyMatch = true
			}
		}
	}
	require.Equal(t, anyMatch, index.Search(c.queries[:length], found), c.name)
	require.Equal(t, want, found, c.name)
	return index
}

func TestDispatchAuditCasesMatchScalar(t *testing.T) {
	for _, c := range dispatchAuditCases() {
		t.Run(c.name, func(t *testing.T) {
			for _, length := range []int{1, 2, 4, 5, 15, 16, 100} {
				checkDispatchAudit(t, c, length)
			}
		})
	}
}

// Counts are chosen per case from a separate calibration pilot. The benchmark calls only
// public Search; it has no strategy bridge, per-call clock or timed counters.
// Latest local: Go 1.27.3 darwin/arm64, GOMAXPROCS=1/GOGC=100, six paired
// samples, <=20k calls/sample (adaptive; no per-call clocks). Default versus
// no-Eq-reuse: eq-unique-miss/100 5475.5 -> 2415.5 ns, eq-repeat/100
// 2873 -> 3103 ns; both 0 B/0 allocations. Exact source, counts, all alternatives
// and production counterchecks: docs/batch-dispatch-audit.md.
func BenchmarkDispatchAudit(b *testing.B) {
	for _, c := range dispatchAuditCases() {
		for _, length := range []int{2, 4, 5, 15, 16, 100} {
			b.Run(fmt.Sprintf("%s/%d", c.name, length), func(b *testing.B) {
				index := checkDispatchAudit(b, c, length)
				found := make([][]int, length)
				for i := range found {
					found[i] = make([]int, 0, len(c.ids))
				}
				b.ReportAllocs()
				b.ResetTimer()
				for range b.N {
					for i := range found {
						found[i] = found[i][:0]
					}
					index.Search(c.queries[:length], found)
				}
			})
		}
	}
}

// The opt-in record describes actual dispatch separately from timed calls.
func TestDispatchAuditRouteFacts(t *testing.T) {
	path := os.Getenv("RULEIX_DISPATCH_AUDIT_OUTPUT")
	if path == "" {
		t.Skip("set RULEIX_DISPATCH_AUDIT_OUTPUT for untimed routing facts")
	}
	report := make(map[string]any)
	for _, c := range dispatchAuditCases() {
		for _, length := range []int{2, 4, 5, 15, 16, 100} {
			index := checkDispatchAudit(t, c, length)
			var work batchWork
			strategy := batchTyped
			if os.Getenv("RULEIX_DISPATCH_AUDIT_STRATEGY") == "Local" {
				strategy = batchLocal
			}
			index.searchBatch(c.queries[:length], make([][]int, length), strategy, &work)
			fact := map[string]any{
				"native": index.native, "bounded": index.nativeBounded, "native-equality": index.nativeEquality,
				"root-type": fmt.Sprintf("%T", index.root), "fallback-offers": work.fallbackOffers,
				"groups": work.groups, "mask-evaluations": work.maskEvaluations,
			}
			if root, ok := index.root.(*allRule[dispatchAuditValue]); ok {
				anchor, _, card := batchAnchor(root, c.queries[0], nil)
				fact["children"], fact["direct-complete"] = len(root.children), root.directIDComplete
				fact["mask-proof"], fact["short-anchor"] = root.narrowMaskPrepared, root.shortBatchAnchor
				generic := 0
				for _, child := range root.children {
					_, specialized := child.(batchMaskOperand[dispatchAuditValue])
					if !specialized {
						generic++
					}
				}
				fact["non-specialized-children"] = generic
				fact["potential-first-anchor"], fact["potential-first-anchor-cardinality"] = anchor, card
			}
			report[fmt.Sprintf("%s/%d", c.name, length)] = fact
		}
	}
	data, err := json.Marshal(report)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, append(data, '\n'), 0o600))
}
