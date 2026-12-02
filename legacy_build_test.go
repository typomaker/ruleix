package ruleix

import (
	"fmt"
	"iter"
	"math"
)

// The removed immutable iterator pipeline is an independent differential oracle
// and historical optimization control. It is absent from production builds.

func buildIndex[C any, ID comparable](
	schema Rule[C],
	entries iter.Seq2[C, ID],
	collectStatistics bool,
	hints *buildStatistics,
) (*Index[C, ID], buildStatistics, error) {
	return buildIndexPhysicalAliases(schema, entries, collectStatistics, hints, buildOptions{
		compilePhysicalAliases: true,
		compileStrictAntonyms:  true,
		// Lossy policies must bound their build state while consuming the one-pass
		// iterator. Compiled leaves accept later values directly, so this does not
		// add a wrapper or another operation to the published search path.
		enableStreaming: true,
	})
}

//nolint:gocognit // The build pipeline is intentionally kept in one linear ownership scope.
func buildIndexPhysicalAliases[C any, ID comparable](
	schema Rule[C],
	entries iter.Seq2[C, ID],
	collectStatistics bool,
	hints *buildStatistics,
	options buildOptions,
) (*Index[C, ID], buildStatistics, error) {
	if entries == nil {
		return nil, buildStatistics{}, fmt.Errorf("ruleix: nil entry sequence")
	}
	ids := &nodeIDAllocator{}
	state := schema.newState(ids, hints)
	if err := validateLossyPolicies(state, "Lossy"); err != nil {
		return nil, buildStatistics{}, err
	}
	_, _, hasMemoryLimit, accountingErr := lossyBuildPressure(state)
	uniqueIDCapacity := 0
	if hints != nil {
		uniqueIDCapacity = capacityHint(hints.uniqueIDs)
	}
	values := make([]ID, 0, uniqueIDCapacity)
	internalIDs := make(map[ID]uint32, uniqueIDCapacity)
	var buildErr error
	entryIndex := 0
	streaming := false
	entries(func(constraint C, id ID) bool {
		if uint64(len(values)) > math.MaxUint32 {
			buildErr = fmt.Errorf("ruleix: at most 2^32 rules are supported")
			return false
		}
		if err := state.validate(constraint); err != nil {
			buildErr = fmt.Errorf("ruleix: entry %d: %w", entryIndex, err)
			return false
		}
		internalID, exists := internalIDs[id]
		if !exists {
			internalID = uint32(len(values))
			internalIDs[id] = internalID
			values = append(values, id)
		}
		// Reuse the ID lookup to avoid checking known-new IDs in ordered postings.
		ids.repeatedID = exists
		state.insert(constraint, internalID)
		entryIndex++
		if shouldCheckBuildPressure(options, entryIndex) {
			state, streaming, buildErr = applyBuildPressure(state, streaming, options.observeWorkingUsage)
			if buildErr != nil {
				return false
			}
		}
		return true
	})
	if buildErr != nil {
		return nil, buildStatistics{}, buildErr
	}
	if !streaming && options.observeWorkingUsage != nil {
		usage, target, hasTarget, pressureErr := lossyBuildPressure(state)
		if pressureErr != nil {
			return nil, buildStatistics{}, pressureErr
		}
		if hasTarget {
			options.observeWorkingUsage(usage, target)
		}
	}
	ix := &Index[C, ID]{root: state, values: values, pool: newBitmapPool()}
	statistics := buildStatistics{entries: entryIndex, uniqueIDs: len(ix.values)}
	return finishIndex(ix, ids, statistics, collectStatistics, hasMemoryLimit, accountingErr, options)
}

func shouldCheckBuildPressure(options buildOptions, entryIndex int) bool {
	return options.enableStreaming &&
		!options.identityLossy &&
		entryIndex%lossyBuildPressureInterval == 0
}

func applyBuildPressure[C any](
	state Rule[C], streaming bool, observe func(usage, target uint64),
) (Rule[C], bool, error) {
	var usage, target uint64
	var hasTarget bool
	if streaming {
		usage, target, hasTarget = lossyStreamingBuildPressure(state)
	} else {
		var err error
		usage, target, hasTarget, err = lossyBuildPressure(state)
		if err != nil {
			return state, streaming, err
		}
	}
	if hasTarget && observe != nil {
		observe(usage, target)
	}
	if !hasTarget || usage <= target {
		return state, streaming, nil
	}
	if streaming {
		fitStreamingPolicies(state)
		return state, true, nil
	}
	compiled, err := compileLossyRules(state, false)
	if err != nil {
		return state, false, err
	}
	return wrapStreamingLossyLeaves(compiled), true, nil
}
