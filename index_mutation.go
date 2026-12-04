package ruleix

import (
	"fmt"
	"math"
	"slices"

	"github.com/RoaringBitmap/roaring/v2"
)

type mutationEntry[C any] struct {
	value C
	id    uint32
}
type indexMutation[C any] struct {
	removed       *roaring.Bitmap
	added         []mutationEntry[C]
	undo          []func()
	seen          map[Rule[C]]Rule[C]
	prepared      map[Rule[C]]func() Rule[C]
	fingerprints  map[*roaring.Bitmap]bitmapFingerprint
	sources       map[*roaring.Bitmap]bitmapSourceState
	changed       bool
	slotsKnown    bool
	slots         uint64
	inverse       *inverseMutationSource
	stableLayouts map[postingOwnerKey]bool
	handleDeltas  map[postingOwnerKey]postingHandleUpdate
}

func (m *indexMutation[C]) rollback() {
	for i := len(m.undo) - 1; i >= 0; i-- {
		m.undo[i]()
	}
}

// Policy and logical wrappers are small schema metadata. Postings are changed
// through private affected payloads; readers can retain their previous pages.
func (m *indexMutation[C]) visit(rule Rule[C]) Rule[C] {
	if previous, ok := m.seen[rule]; ok {
		return previous
	}
	original := rule
	var result Rule[C]
	switch r := rule.(type) {
	case *allRule[C]:
		children := make([]Rule[C], len(r.children))
		for i, child := range r.children {
			children[i] = m.visit(child)
		}
		result = &allRule[C]{children: children}
	case *inspectRule[C]:
		result = &inspectRule[C]{dst: r.dst, child: m.visit(r.child)}
	case *inspectionDetailsRule[C]:
		clone := *r
		clone.child = m.visit(r.child)
		clone.details.DistinctValues, clone.details.DistinctValuesAvailable = 0, false
		clone.details.GranularityValue, clone.details.GranularityAvailable = 0, false
		result = &clone
	case *streamingAdaptiveLeaf[C]:
		child := m.visit(r.child)
		approximate := r.approximate
		if precision, ok := child.(interface{ mutablePrecisionLossy() bool }); ok {
			approximate = precision.mutablePrecisionLossy()
		}
		result = &streamingAdaptiveLeaf[C]{child: child, approximate: approximate}
	default:
		if plan := m.prepared[original]; plan != nil {
			result = resetMutationPrecision(plan())
			break
		}
		rule = resetMutationPrecision(rule)
		mutable, ok := rule.(interface{ mutate(*indexMutation[C]) })
		if !ok {
			panic("ruleix: unsupported mutable rule")
		}
		mutable.mutate(m)
		result = resetMutationPrecision(rule)
	}
	m.seen[original] = result
	return result
}

type pendingID[C any, ID comparable] struct {
	slot     uint32
	previous uint32
	existed  bool
	present  bool
	values   []C
}

func (ix *Index[C, ID]) planUpsert(ids []ID, constraints [][]C) (
	map[ID]*pendingID[C, ID], uint64, *indexMutation[C], error,
) {
	for row, values := range constraints {
		for column, value := range values {
			if err := ix.writeRoot.validate(value); err != nil {
				return nil, 0, nil, fmt.Errorf("ruleix: ID row %d constraint %d: %w", row, column, err)
			}
		}
	}
	pending := make(map[ID]*pendingID[C, ID], len(ids))
	entries := make([]pendingID[C, ID], 0, len(ids))
	for _, id := range ids {
		if pending[id] == nil {
			entries = append(entries, pendingID[C, ID]{})
			pending[id] = &entries[len(entries)-1]
		}
	}
	for id, entry := range pending {
		if slot, exists := ix.slots[id]; exists {
			entry.slot, entry.previous, entry.existed = slot, slot, true
			entry.present = true
		}
	}
	removed := roaring.New()
	slots := uint64(ix.values.Len())
	for row, id := range ids {
		entry := pending[id]
		if entry.existed {
			removed.Add(entry.previous)
		}
		if len(constraints[row]) != 0 && !entry.present {
			if slots > math.MaxUint32 {
				return nil, 0, nil, fmt.Errorf("ruleix: at most 2^32 rules are supported")
			}
			entry.slot = uint32(slots)
			slots++
		}
		entry.values = constraints[row]
		entry.present = len(constraints[row]) != 0
	}

	total := 0
	for _, entry := range pending {
		total += len(entry.values)
	}
	m := &indexMutation[C]{removed: removed, seen: make(map[Rule[C]]Rule[C]), added: make([]mutationEntry[C], 0, total)}
	m.slotsKnown, m.slots = true, slots
	m.sources = ix.sourceFingerprints
	for _, entry := range entries {
		for _, value := range entry.values {
			m.added = append(m.added, mutationEntry[C]{value, entry.slot})
		}
	}
	if ix.inverseColumns != nil && len(pending) <= inversePatchIDs {
		m.inverse = &inverseMutationSource{columns: ix.inverseColumns, owners: ix.postingOwners, valid: true}
	}
	return pending, slots, m, nil
}

// Upsert immediately adds or replaces complete constraint sets. An empty set
// deletes its ID. Input lengths must match. Duplicate IDs are processed in order.
// Calls are serialized with Sync; Search observes the complete batch. On error
// the previous contents and generation are preserved. Callers must not mutate
// inputs during this call. Extracted reference-valued keys must remain stable
// while indexed; the caller may reuse the constraint slices after return.
func (ix *Index[C, ID]) Upsert(ids []ID, constraints [][]C) error {
	if len(ids) != len(constraints) {
		return fmt.Errorf("ruleix: constraint batch length differs from IDs")
	}
	if len(ids) == 0 {
		return nil
	}
	ix.writers.Lock()
	defer ix.writers.Unlock()
	if !ix.mutable {
		return fmt.Errorf("ruleix: index does not support updates")
	}
	pending, slots, m, err := ix.planUpsert(ids, constraints)
	if err != nil {
		return err
	}
	m.prepare(ix.writeRoot)
	if ix.markUnchangedUpsert(pending, m) {
		ix.repairUnchangedInverse(m)
		return nil
	}
	snapshots := capturePostingHandles(ix.writeRoot)
	ix.mu.Lock()
	ix.sourceFingerprints = nil
	var maintenance func()
	var prepared *bitmapSearchPreparation
	defer ix.finishWriterPublication(&maintenance, &prepared)
	original := ix.writeRoot
	next := m.visit(original)
	// Fitting is performed while the mutation journal can still restore touched
	// dictionaries, postings, and precision controllers on a hard-limit error.
	next, _, err = refreshStreamingLossyDetails(next)
	if err != nil {
		m.rollback()
		ix.restorePostingHandles()
		return err
	}
	handleUpdates, err := planPostingHandles(next, ix.postingOwners, snapshots, m.stablePostingLayouts())
	if err != nil {
		m.rollback()
		ix.restorePostingHandles()
		return err
	}
	handleUpdates = m.appendHandleDeltas(handleUpdates)
	releaseMutablePreparation(next)
	ix.values.grow(slots)
	if ix.trackEntries {
		for uint64(len(ix.counts)) < slots {
			ix.counts = append(ix.counts, 0)
		}
	}
	ix.ensureNextGeneration()
	for id, entry := range pending {
		previous := entry.previous
		if entry.existed {
			if ix.trackEntries {
				ix.entryCount -= int(ix.counts[previous])
				ix.counts[previous] = 0
			}
			if len(entry.values) == 0 || previous != entry.slot {
				var zero ID
				ix.values.set(previous, zero)
				ix.live.Remove(previous)
				ix.touched.Remove(previous)
			}
		}
		if len(entry.values) == 0 {
			delete(ix.slots, id)
			continue
		}
		if !ix.stableIDs || ix.values.get(entry.slot) != id {
			ix.values.set(entry.slot, id)
		}
		ix.slots[id] = entry.slot
		ix.live.Add(entry.slot)
		ix.touched.Add(entry.slot)
		if ix.trackEntries {
			ix.counts[entry.slot] = uint32(len(entry.values))
			ix.entryCount += int(ix.counts[entry.slot])
		}
	}
	ix.writeRoot = next
	added := m.added
	m.undo, m.seen, m.added, m.prepared = nil, nil, nil, nil
	ix.root, ix.observedRoot = nil, nil
	ix.exclusions, ix.observedExclusions = nil, nil
	beforeCompaction := ix.values.Len()
	ix.compactSlots()
	fingerprints := m.fingerprints
	if ix.values.Len() != beforeCompaction {
		fingerprints = nil // Slot renaming replaces payloads and invalidates their fingerprints.
	}
	prepared = ix.prepareMutableSearch(fingerprints, m.sources)
	if fingerprints != nil {
		ix.applyPostingHandleUpdates(handleUpdates)
	} else {
		// Precision changes and slot renaming keep their coarse final binding.
		ix.publishPostingHandles(snapshots)
	}
	maintenance = m.finishHandleDeltas(ix.inverseAfterUpsert(m, added, len(pending), ix.values.Len() != beforeCompaction))
	m.fingerprints = nil
	return nil
}

// Sync removes every ID not upserted since the previous Sync and starts the
// next generation. Two consecutive calls without Upsert clear the index.
// It does not wait for application workers: callers must join them before Sync.
func (ix *Index[C, ID]) Sync() error {
	ix.writers.Lock()
	defer ix.writers.Unlock()
	ix.mu.Lock()
	ix.sourceFingerprints = nil
	var maintenance func()
	var prepared *bitmapSearchPreparation
	defer ix.finishWriterPublication(&maintenance, &prepared)
	if !ix.mutable {
		return fmt.Errorf("ruleix: index does not support updates")
	}
	target := ix.syncedGeneration + 1
	if target == 0 {
		target = 1
	}
	removed := snapshotPosting(ix.live)
	removed.AndNot(ix.touched)
	m := &indexMutation[C]{removed: removed, seen: make(map[Rule[C]]Rule[C])}
	snapshots := capturePostingHandles(ix.writeRoot)
	next := m.visit(ix.writeRoot)
	next, _, err := refreshStreamingLossyDetails(next)
	if err != nil {
		m.rollback()
		ix.restorePostingHandles()
		return err
	}
	if _, err := planPostingHandles(next, ix.postingOwners, snapshots); err != nil {
		m.rollback()
		ix.restorePostingHandles()
		return err
	}
	releaseMutablePreparation(next)
	ix.writeRoot = next
	removed.Iterate(func(slot uint32) bool {
		delete(ix.slots, ix.values.get(slot))
		if ix.trackEntries {
			ix.entryCount -= int(ix.counts[slot])
			ix.counts[slot] = 0
		}
		var zero ID
		ix.values.set(slot, zero)
		return true
	})
	ix.live.AndNot(removed)
	ix.live.RunOptimize()
	ix.touched.Clear()

	ix.syncedGeneration = target
	m.undo, m.seen, m.added, m.prepared = nil, nil, nil, nil
	ix.root, ix.observedRoot = nil, nil
	ix.exclusions, ix.observedExclusions = nil, nil
	beforeCompaction := ix.values.Len()
	ix.compactSlots()
	if cap(ix.counts) > len(ix.counts) {
		ix.counts = slices.Clone(ix.counts)
	}
	prepared = ix.prepareMutableSearch(nil, nil)
	ix.publishPostingHandles(snapshots)
	maintenance = ix.inverseAfterSync(removed, ix.values.Len() != beforeCompaction)
	return nil
}

func (ix *Index[C, ID]) ensureNextGeneration() {
	if ix.syncedGeneration != math.MaxUint64 {
		return
	}
	ix.syncedGeneration = 0
}

func (ix *Index[C, ID]) universe() *roaring.Bitmap {
	bits := roaring.New()
	if !ix.mutable {
		bits.AddRange(0, uint64(ix.values.Len()))
		return bits
	}
	bits = snapshotPosting(ix.live)
	bits.RunOptimize()
	preparePrivatePosting(bits)
	return bits
}

func (ix *Index[C, ID]) prepareMutableSearch(
	fingerprints map[*roaring.Bitmap]bitmapFingerprint,
	sources map[*roaring.Bitmap]bitmapSourceState,
) *bitmapSearchPreparation {
	var prepared *bitmapSearchPreparation
	ix.root, ix.rootMetrics, ix.localInspectors = ix.writeRoot, nil, nil
	_, _, hasLimit, accountingErr := lossyBuildPressure(ix.writeRoot)
	hasLimit = hasLimit || hasMutableMemoryLimit(ix.writeRoot)
	_, _, err := finishIndex(ix, &nodeIDAllocator{next: nodeID(ix.nodes), mutable: true},
		buildStatistics{entries: ix.entryCount, uniqueIDs: int(ix.live.GetCardinality())}, false, hasLimit, accountingErr,
		buildOptions{compilePhysicalAliases: true, compileStrictAntonyms: true,
			preparedFingerprints: fingerprints, preparedSources: sources, bitmapPreparation: &prepared,
			sourceRegistry: ix.sourceRegistry})
	if err != nil {
		panic(fmt.Sprintf("ruleix: validated index preparation failed: %v", err))
	}
	return prepared
}
