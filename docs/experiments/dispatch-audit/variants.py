"""Isolated routing ablations; none changes the checked-out production source."""

NAMES = ["local", "short-2", "no-short", "fixed-anchor", "generic-operands", "specialized-only",
         "no-eq-reuse", "no-boundary-reuse", "expensive-first", "no-empty-group", "no-capability-guard",
         "no-native-batch", "no-exclusion-call", "no-anchor-reuse", "no-wildcard-merge", "no-small-native",
         "typed-only"]


def replace(text, old, new):
    if text.count(old) != 1:
        raise RuntimeError("Routing source changed; expected one occurrence: " + old)
    return text.replace(old, new)


def apply(directory, name):
    if name not in NAMES:
        raise RuntimeError("Unknown audit variant " + name)
    files = {path.name: path.read_text() for path in directory.glob("*.go") if not path.name.endswith("_test.go")}
    batch, typed = files["search_batch.go"], files["batch_typed.go"]
    if name == "local":
        batch = replace(batch, "return ix.searchBatch(conditions, found, batchTyped, nil)",
                        "return ix.searchBatch(conditions, found, batchLocal, nil)")
    if name in {"short-2", "no-short"}:
        batch = replace(batch, "len(conditions) >= 5 && strategy == batchTyped",
                        "len(conditions) >= " + ("2" if name == "short-2" else "16") + " && strategy == batchTyped")
    if name == "fixed-anchor":
        needle = "func batchAnchor[T any](root *allRule[T], value T, work *batchWork) (int, batchPostingSource[T], uint64) {"
        batch = replace(batch, needle, needle + '''
 if root.shortBatchAnchor != 0 {
  child := int(root.shortBatchAnchor)-1
  source := root.children[child].(batchPostingSource[T])
  if work != nil {work.anchorLookups++}
  posting := source.candidateMaskPosting(value)
  if posting == nil {return child,source,0}
  return child,source,posting.cardinality()
 }
''')
    if name == "generic-operands":
        typed = replace(typed, "if operand, ok := rule.(batchMaskOperand[T]); ok {",
                        "if operand, ok := rule.(batchMaskOperand[T]); false && ok {")
    if name == "specialized-only":
        start = typed.index("\t\t\tif operand, ok := rule.(batchMaskOperand[T]); ok {")
        end = typed.index("\n\t\t\talive := false", start)
        typed = typed[:start] + "\t\t\trule.(batchMaskOperand[T]).applyBatchMasks(values, rows, ids, masks, work)" + typed[end:]
    if name == "no-eq-reuse":
        start = typed.index("\tcount := 0", typed.index("func (r *eqRule"))
        stop = typed.index("// A compiled Between", start)
        typed = typed[:start] + '''
 var wildcard uint64
 for slot,id := range ids {if r.wildcard.Contains(id) {wildcard |= uint64(1)<<slot}}
 for i,row := range rows {
  if masks[i]==0 {continue}
  var posting *equalitySet
  if value,present := r.get(values[row]);present {posting=r.values.get(r.equalityKey(value))}
  masks[i] &= batchEqualityMask(posting,ids,wildcard)
  if work!=nil {work.maskEvaluations++}
 }
}

''' + typed[stop:]
        # The old arrays are retained only in the scratch-size diagnostic expression.
    if name == "no-boundary-reuse":
        start = typed.index("\t\tclass := count - 1", typed.index("func (r *smallBetweenRule"))
        end = typed.index("\n\t}\n}", start)
        typed = typed[:start] + '''
  masks[i] &= batchBoundMask(pairs[:len(ids)],key,fromWild,untilWild)
  count++
  if work!=nil {work.maskEvaluations++}
''' + typed[end:]
    if name == "expensive-first":
        typed = replace(typed, "cheap != (pass == 0)", "cheap != (pass == 1)")
    if name == "no-empty-group":
        batch = replace(batch, "if strategy == batchTyped && card > 2*allCandidateScanLimit", "if false && strategy == batchTyped && card > 2*allCandidateScanLimit")
    if name == "no-capability-guard":
        batch = replace(batch, "if strategy == batchTyped && !root.narrowMaskPrepared {", "if false && strategy == batchTyped && !root.narrowMaskPrepared {")
    if name == "no-native-batch":
        batch = replace(batch, "if len(conditions) >= 16 && ix.native && !ix.nativeBounded && !ix.nativeEquality {",
                        "if false && len(conditions) >= 16 && ix.native && !ix.nativeBounded && !ix.nativeEquality {")
    if name == "no-exclusion-call":
        batch = replace(batch, "if !isExcluded(ix.exclusions, values[row], id, local.pool) {",
                        "if len(ix.exclusions) == 0 || !isExcluded(ix.exclusions, values[row], id, local.pool) {")
    if name == "no-anchor-reuse":
        typed = replace(typed, "if i == 0 || key != previous {", "if i >= 0 || key != previous {")
    if name == "no-wildcard-merge":
        files["native_search.go"] = replace(files["native_search.go"], "if candidate.wildcardIDs != nil && candidate.bits == nil {", "if false && candidate.wildcardIDs != nil && candidate.bits == nil {")
    if name == "no-small-native":
        files["native_search.go"] = replace(files["native_search.go"], "ok && estimate.estimateCardinality(value) <= allCandidateScanLimit", "false && ok && estimate.estimateCardinality(value) <= allCandidateScanLimit")
    if name == "typed-only":
        start = batch.index("\tif strategy != batchSubgroups && strategy != batchCandidates && strategy != batchTyped {")
        end = batch.index("\n\tmatched := false", start)
        batch = batch[:start] + batch[end:]
        start = batch.index("\tswitch strategy {")
        end = batch.index("\n\tmatched := false", start)
        batch = batch[:start] + "\tbatchTypedMasks(root, values, rows, ids, masks, anchor, work)" + batch[end:]
        analysis = files["batch_analysis.go"]
        start = analysis.index("func batchMask[")
        stop = analysis.index("\nvar batchFullPlanPool", start)
        files["batch_analysis.go"] = "package ruleix\n\n" + analysis[start:stop] + "\n"
    files["search_batch.go"], files["batch_typed.go"] = batch, typed
    changed = []
    for name, text in files.items():
        path = directory / name
        if path.read_text() != text:
            path.write_text(text)
            changed.append(name)
    if not changed:
        raise RuntimeError("Ablation changed no production source")
    return sorted(changed)
