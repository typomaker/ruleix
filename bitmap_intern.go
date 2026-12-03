package ruleix

import (
	"cmp"
	"slices"

	"github.com/RoaringBitmap/roaring/v2"
)

// bitmapInterner replaces equal immutable posting lists with one canonical
// bitmap. Checksum narrows candidates cheaply; Equals preserves correctness in
// the event of a collision.
type bitmapInterner struct {
	canonical         map[bitmapFingerprint]internedBitmap
	collisions        map[bitmapFingerprint][]internedBitmap
	nextID            physicalSourceID
	cloneNew          bool
	cacheFingerprints bool
	// This pass may seed the writer's next cache; only current native sources
	// survive post-publication filtering, outside the Search lock.
	fingerprints  map[*roaring.Bitmap]bitmapFingerprint
	sources       map[*roaring.Bitmap]bitmapSourceState
	registry      *bitmapSourceRegistry
	singletonRefs []uint32
	preparation   *bitmapSearchPreparation
}

// Small postings are cheaper to hash directly and do not need cache entries.
const bitmapFingerprintCacheMinCardinality = 256

// physicalSourceID names a collision-checked immutable bitmap. Static/coarse
// preparation uses pass-local IDs; exact mutable publication preserves retained
// equality IDs in its writer registry. Zero means no bitmap source.
type physicalSourceID uint32

type internedBitmap struct {
	bits *roaring.Bitmap
	id   physicalSourceID
}

type bitmapFingerprint struct {
	checksum    uint64
	cardinality uint64
}

func newBitmapInterner() *bitmapInterner {
	return &bitmapInterner{
		canonical: make(map[bitmapFingerprint]internedBitmap),
		nextID:    1,
	}
}

func (i *bitmapInterner) intern(target **roaring.Bitmap) {
	i.internSource(target)
}

func (i *bitmapInterner) internSource(target **roaring.Bitmap) physicalSourceID {
	bits := *target
	// Cached immutable sources already include cardinality. Consult them before
	// walking containers; only previously unknown sources need that traversal.
	if i.cacheFingerprints {
		if i.sources != nil {
			if source, found := i.sources[bits]; found {
				return i.internSourceWithFingerprint(target, source.fingerprint())
			}
		}
		if fingerprint, found := i.fingerprints[bits]; found {
			return i.internSourceWithFingerprint(target, fingerprint)
		}
	}
	cardinality := bits.GetCardinality()
	cache := i.cacheFingerprints && cardinality >= bitmapFingerprintCacheMinCardinality
	fingerprint := bitmapFingerprint{checksum: bits.Checksum(), cardinality: cardinality}
	source := i.internSourceWithFingerprint(target, fingerprint)
	if cache {
		if i.fingerprints == nil {
			i.fingerprints = make(map[*roaring.Bitmap]bitmapFingerprint)
		}
		// Retain only canonical targets, which the interner already owns.
		i.fingerprints[*target] = fingerprint
	}
	return source
}

func (i *bitmapInterner) internSourceWithFingerprint(
	target **roaring.Bitmap,
	fingerprint bitmapFingerprint,
) physicalSourceID {
	bits := *target
	if i.singletonRefs != nil && fingerprint.cardinality == 1 {
		i.singletonRefs[bits.Minimum()]++
	}
	canonical := i.canonical[fingerprint]
	if canonical.bits == nil {
		if i.cloneNew {
			bits = bits.Clone()
			*target = bits
		}
		id := i.allocateSourceID()
		i.canonical[fingerprint] = internedBitmap{bits: bits, id: id}
		return id
	}
	if canonical.bits == bits || canonical.bits.Equals(bits) {
		*target = canonical.bits
		return canonical.id
	}
	for _, collision := range i.collisions[fingerprint] {
		if collision.bits == bits || collision.bits.Equals(bits) {
			*target = collision.bits
			return collision.id
		}
	}
	if i.collisions == nil {
		i.collisions = make(map[bitmapFingerprint][]internedBitmap)
	}
	if i.cloneNew {
		bits = bits.Clone()
		*target = bits
	}
	id := i.allocateSourceID()
	i.collisions[fingerprint] = append(i.collisions[fingerprint], internedBitmap{bits: bits, id: id})
	return id
}

func (i *bitmapInterner) allocateSourceID() physicalSourceID {
	if i.registry != nil && i.registry.free != nil && !i.registry.free.IsEmpty() {
		id := i.registry.free.Minimum()
		i.registry.free.Remove(id)
		return physicalSourceID(id)
	}
	id := i.nextID
	i.nextID++
	if id == 0 {
		panic("ruleix: physical bitmap source ID overflow")
	}
	return id
}

type bitmapInternable interface {
	internBitmaps(*bitmapInterner)
}

func internRuleBitmaps[T any](rule Rule[T]) {
	internRuleWith(newBitmapInterner(), rule)
}

func internRuleWith[T any](interner *bitmapInterner, rule Rule[T]) {
	if observed, ok := rule.(*inspectedRuntimeRule[T]); ok {
		internRuleWith(interner, observed.child)
		return
	}
	if all, ok := rule.(*allRule[T]); ok {
		for _, child := range all.children {
			internRuleWith(interner, child)
		}
		return
	}
	if internable, ok := rule.(bitmapInternable); ok {
		internable.internBitmaps(interner)
	}
}

// compileAllEqualityClasses assigns ordinals only to source pairs that occur
// in more than one physical child of the same All. All maps and collision
// bookkeeping are build-local and become unreachable before publication.
func compileAllEqualityClasses[T any](rule Rule[T]) {
	if observed, ok := rule.(*inspectedRuntimeRule[T]); ok {
		compileAllEqualityClasses(observed.child)
		return
	}
	all, ok := rule.(*allRule[T])
	if !ok {
		return
	}
	all.compiledEqualityClasses = true
	for _, child := range all.children {
		compileAllEqualityClasses(child)
	}
	sourceCount := 0
	for _, child := range all.children {
		if compiler, ok := unwrapExecutionRule(child).(equalityClassCompiler); ok {
			sourceCount += compiler.equalitySourceCount()
		}
	}
	occurrences := make(map[equalitySourcePair]equalitySourceOccurrence, sourceCount)
	counter := equalitySourceOwnerCounter{occurrences: occurrences}
	for childIndex, child := range all.children {
		compiler, ok := unwrapExecutionRule(child).(equalityClassCompiler)
		if !ok {
			continue
		}
		counter.owner = childIndex + 1
		compiler.visitEqualitySources(counter.visit)
	}
	pairs := make([]equalitySourcePair, 0, len(occurrences))
	for pair, entry := range occurrences {
		if entry.owners >= 2 {
			pairs = append(pairs, pair)
		}
	}
	slices.SortFunc(pairs, func(a, b equalitySourcePair) int {
		if a.wildcard != b.wildcard {
			return cmp.Compare(a.wildcard, b.wildcard)
		}
		return cmp.Compare(a.posting, b.posting)
	})
	classes := make(map[equalitySourcePair]uint32, len(pairs))
	for _, pair := range pairs {
		all.equalityClassCount++
		classes[pair] = all.equalityClassCount
	}
	if len(classes) == 0 {
		return
	}
	for _, child := range all.children {
		if compiler, ok := unwrapExecutionRule(child).(equalityClassCompiler); ok {
			compiler.assignEqualityClasses(classes)
		}
	}
}

type equalitySourceOwnerCounter struct {
	occurrences map[equalitySourcePair]equalitySourceOccurrence
	owner       int
}

type equalitySourceOccurrence struct {
	lastOwner int
	owners    int
}

func (c *equalitySourceOwnerCounter) visit(pair equalitySourcePair) {
	entry := c.occurrences[pair]
	if entry.lastOwner == c.owner {
		return
	}
	entry.lastOwner = c.owner
	entry.owners++
	c.occurrences[pair] = entry
}
