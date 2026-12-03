package ruleix

import "github.com/RoaringBitmap/roaring/v2"

// Published records distinguish known content hashes from actual preparation.
// Readiness is also distinct from Roaring's copy-on-write root flag: a private
// mutation can add unmarked containers while that flag stays true.
type bitmapSearchPreparation struct {
	published    map[*roaring.Bitmap]bitmapSourceState
	done         map[*roaring.Bitmap]struct{}
	reuse        bool
	fingerprints map[*roaring.Bitmap]bitmapFingerprint
	registry     *bitmapSourceRegistry
	wildcards    map[any]struct{}
}

func bitmapPreparationFromInterners(interners []*bitmapInterner) *bitmapSearchPreparation {
	if len(interners) == 0 {
		return nil
	}
	return interners[0].preparation
}

func prepareBitmapForSearchWith(bits *roaring.Bitmap, prepared *bitmapSearchPreparation) {
	if prepared != nil && prepared.reuse {
		if source, found := prepared.published[bits]; found && source.prepared {
			return
		}
		if _, ready := prepared.done[bits]; ready {
			return
		}
	}
	prepareBitmapForSearch(bits)
	if prepared != nil {
		prepared.done[bits] = struct{}{}
	}
}

func (p *bitmapSearchPreparation) ready(bits *roaring.Bitmap) bool {
	if _, found := p.done[bits]; found {
		return true
	}
	source, found := p.published[bits]
	return p.reuse && found && source.prepared
}

func prepareSearchObject(rule any, prepared *bitmapSearchPreparation) {
	if contextual, ok := rule.(interface {
		prepareSearchWith(*bitmapSearchPreparation)
	}); ok {
		contextual.prepareSearchWith(prepared)
	} else if preparer, ok := rule.(ruleSearchPreparer); ok {
		preparer.prepareSearch()
	}
}

func prepareRuleSearchWith[T any](rule Rule[T], prepared *bitmapSearchPreparation) {
	if finalizer, ok := any(rule).(buildFinalizer); ok {
		finalizer.finalizeBuild()
	}
	if observed, ok := rule.(*inspectedRuntimeRule[T]); ok {
		prepareRuleSearchWith(observed.child, prepared)
		return
	}
	prepareSearchObject(rule, prepared)
}
