package ruleix

import (
	"cmp"
	"testing"

	"github.com/stretchr/testify/require"
)

type classReuseRule struct {
	Rule[int]
	pairs       []equalitySourcePair
	visits      int
	assignments int
	classes     map[equalitySourcePair]uint32
}

func (r *classReuseRule) equalitySourceCount() int { return len(r.pairs) }
func (r *classReuseRule) visitEqualitySources(visit func(equalitySourcePair)) {
	r.visits++
	for _, pair := range r.pairs {
		visit(pair)
	}
}
func (r *classReuseRule) assignEqualityClasses(classes map[equalitySourcePair]uint32) {
	r.assignments++
	r.classes = classes
}

func TestEqualityClassReuseCertifiesOwnersAndAssignments(t *testing.T) {
	pair := equalitySourcePair{wildcard: 1, posting: 2}
	a := &classReuseRule{pairs: []equalitySourcePair{pair}}
	b := &classReuseRule{pairs: []equalitySourcePair{pair}}
	group := func() *allRule[int] { return &allRule[int]{children: []Rule[int]{a, b}} }
	registry := &bitmapSourceRegistry{}
	first := group()
	compileMutableEqualityClasses[int](first, registry)
	require.Equal(t, uint32(1), first.equalityClassCount)
	require.Equal(t, 1, a.visits)
	require.Equal(t, 1, a.assignments)
	second := group()
	compileMutableEqualityClasses[int](second, registry)
	require.Equal(t, first.equalityClassCount, second.equalityClassCount)
	require.Equal(t, 1, a.visits, "unchanged owner sources must not be enumerated")
	require.Equal(t, 1, a.assignments)
	registry.invalidateEqualityClasses(a)
	compileMutableEqualityClasses[int](group(), registry)
	require.Equal(t, 2, a.visits)
	// Another class scope can overwrite a leaf's fields. Its fresh binding
	// invalidates the old group even if that group's source pairs did not change.
	single := &allRule[int]{children: []Rule[int]{a}}
	compileMutableEqualityClasses[int](single, registry)
	compileMutableEqualityClasses[int](group(), registry)
	require.Equal(t, 4, a.visits)
	// A non-equality runtime releases all old layouts and owner references.
	compileMutableEqualityClasses[int](&classReuseRule{}, registry)
	require.Empty(t, registry.equalityClasses.layouts)
	require.Empty(t, registry.equalityClasses.bindings)
}

func TestEqualityClassReuseTracksOrderNestedAndObservedScopes(t *testing.T) {
	pair := equalitySourcePair{wildcard: 1}
	a := &classReuseRule{pairs: []equalitySourcePair{pair}}
	b := &classReuseRule{pairs: []equalitySourcePair{pair}}
	c := &classReuseRule{pairs: []equalitySourcePair{pair}}
	registry := &bitmapSourceRegistry{}
	build := func() Rule[int] {
		return &inspectedRuntimeRule[int]{child: &allRule[int]{children: []Rule[int]{
			&allRule[int]{children: []Rule[int]{a, b}}, c,
		}}}
	}
	compileMutableEqualityClasses(build(), registry)
	compileMutableEqualityClasses(build(), registry)
	require.Equal(t, 1, a.visits)
	require.Equal(t, 1, c.visits)
	reordered := &allRule[int]{children: []Rule[int]{b, a}}
	compileMutableEqualityClasses[int](reordered, registry)
	require.Equal(t, 2, a.visits)
	require.Len(t, registry.equalityClasses.layouts, 1)
	require.NotContains(t, registry.equalityClasses.bindings, c)
	compileMutableEqualityClasses[int](&allRule[int]{}, registry)
	require.Empty(t, registry.equalityClasses.layouts)
	require.Empty(t, registry.equalityClasses.bindings)
}

func TestEqualityClassReuseStaticCompilationAndNilInvalidation(t *testing.T) {
	var registry *bitmapSourceRegistry
	a := &classReuseRule{pairs: []equalitySourcePair{{wildcard: 1}}}
	require.NotPanics(t, func() { registry.invalidateEqualityClasses(a) })
	group := &allRule[int]{children: []Rule[int]{a, a}}
	compileMutableEqualityClasses[int](group, nil)
	compileMutableEqualityClasses[int](group, nil)
	require.Equal(t, uint32(1), group.equalityClassCount, "recompiling must reset dense ordinals")
	require.Equal(t, 4, a.visits)
}

func TestMutableEqualityClassReuseDuringOrderedUpdates(t *testing.T) {
	type constraint struct{ a, b, threshold int }
	schema := All(
		Include(func(c constraint) (int, bool) { return c.a, true }),
		Include(func(c constraint) (int, bool) { return c.b, true }),
		GreaterOrEqual(func(c constraint) (int, bool) { return c.threshold, true }, cmp.Compare[int]),
	)
	ix, err := New[constraint, int](schema).Build()
	require.NoError(t, err)
	ids, rows := make([]int, 1024), make([][]constraint, 1024)
	for n := range ids {
		ids[n] = n
		rows[n] = []constraint{{a: n % 2, b: n % 2, threshold: n % 3}}
	}
	require.NoError(t, ix.Upsert(ids, rows))
	cache := ix.sourceRegistry.equalityClasses
	require.NotEmpty(t, cache.layouts)
	old := append([]equalityClassOwner(nil), cache.layouts[0].owners...)
	queries := []constraint{{a: 0, b: 0, threshold: 1}, {a: 1, b: 1, threshold: 7}}
	for step := range 3 {
		rows[0][0].threshold = 5 + step
		require.NoError(t, ix.Upsert(ids[:1], rows[:1]))
		for _, owner := range old {
			require.Same(t, owner.binding, cache.bindings[owner.owner], "ordered changes retain equality classes")
		}
		reference, _, err := buildIndex[constraint, int](schema, func(yield func(constraint, int) bool) {
			for n := range rows {
				if !yield(rows[n][0], ids[n]) {
					return
				}
			}
		}, false, nil)
		require.NoError(t, err)
		actual, expected := make([][]int, len(queries)), make([][]int, len(queries))
		ix.Search(queries, actual)
		reference.Search(queries, expected)
		require.Equal(t, expected, actual)
	}
	rows[0][0].a = 1
	require.NoError(t, ix.Upsert(ids[:1], rows[:1]))
	for _, owner := range old {
		require.NotSame(t, owner.binding, cache.bindings[owner.owner], "changed source invalidates the class scope")
	}
}
