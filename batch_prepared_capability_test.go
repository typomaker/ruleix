package ruleix

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// A possible future Local mask implementation is not automatically a batch
// implementation. Embedding Rule deliberately exposes no specialized methods.
type localOnlyPreparedMask struct{ Rule[int] }

func (localOnlyPreparedMask) applyCandidateMask(_ int, _ []uint32, active uint64) uint64 {
	return active
}
func (localOnlyPreparedMask) applyPackedEqualityMask(_ int, _ []uint32, active uint64,
	_ int, _ *localAllIntersection,
) uint64 {
	return active
}

func TestPreparedBatchProofRejectsLocalOnlyMasks(t *testing.T) {
	equality := Include(func(v int) (int, bool) { return v, true })
	localOnly := localOnlyPreparedMask{equality}
	_, local := any(localOnly).(candidateMaskOperand[int])
	_, batch := any(localOnly).(batchMaskOperand[int])
	require.True(t, local)
	require.False(t, batch)
	root := &allRule[int]{children: []Rule[int]{equality, localOnly}}
	root.prepareNarrowMaskOperands()
	require.False(t, root.narrowMaskPrepared)
	require.Zero(t, root.shortBatchAnchor)
}

func TestTypedOperandInvariantFailsBeforeGenericExecution(t *testing.T) {
	equality := Include(func(v int) (int, bool) { return v, true })
	root := &allRule[int]{children: []Rule[int]{equality, localOnlyPreparedMask{equality}}}
	require.PanicsWithValue(t, "ruleix: batch operand lacks Build-prepared masks", func() {
		batchTypedMasks(root, []int{1}, []int{0}, []uint32{0}, []uint64{1}, 0, nil)
	})
}

// A future non-equality mask must prove both Typed group lanes at Build.
type boundaryOnlyPreparedMask struct{ localOnlyPreparedMask }

func (boundaryOnlyPreparedMask) applyBatchMasks([]int, []int, []uint32, []uint64, *batchWork) {}

func TestPreparedBatchProofRequiresTinyNonEqualityMasks(t *testing.T) {
	equality := Include(func(v int) (int, bool) { return v, true })
	boundaryOnly := boundaryOnlyPreparedMask{localOnlyPreparedMask{equality}}
	_, batch := any(boundaryOnly).(batchMaskOperand[int])
	require.True(t, batch)
	_, tiny := any(boundaryOnly).(tinyBatchMaskOperand[int])
	require.False(t, tiny)
	root := &allRule[int]{children: []Rule[int]{equality, boundaryOnly}}
	root.prepareNarrowMaskOperands()
	require.False(t, root.narrowMaskPrepared)
	require.Zero(t, root.shortBatchAnchor)
}
