//go:build !ruleix_exactgrid

package ruleix

// Keep experimental state and branches out of normal indexes and postings.
type cellPlan[T any] struct{}
type cellMask struct{}

func (*cellMask) maskHit(uint32) (bool, bool)                                { return false, false }
func (*Index[C, ID]) compileCells(*buildOptions, bool) error                 { return nil }
func (*Index[C, ID]) finishCells()                                           {}
func (*Index[C, ID]) hasCells() bool                                         { return false }
func (*Index[C, ID]) cellSearch([]C, [][]ID, batchStrategy, *batchWork) bool { panic("unreachable") }

const defaultGrid = gridAuto
