from pathlib import Path
import subprocess
R=Path('/private/tmp/ruleix-miss-localization-20261207');repo=Path('/Users/albertsultanov/Project/ruleix')
s=subprocess.check_output(['git','show','f6e355f4:index_search.go'],cwd=repo).decode()
start=s.index('\tif len(exclusions) == 0 && pool.candidateMask != nil &&\n',s.index('func searchAllMatches'))
end=len(s);assert s.endswith('\n}\n')
prefix=s[:start].replace('\tvar inlineChecked [1]uint64\n','')
call='\tfinishRankedAllMatches(root, values, pool, exclusions, value, dst, metrics, rankedChildren, buffer)\n}\n\n'
helper='''// finishRankedAllMatches owns materialization and output work after ranking.
// An empty ranking returns before this frame and its equality scratch are needed.
// Keep the exact ranked inputs so no getter or cardinality estimate is repeated.
func finishRankedAllMatches[C any, ID comparable](
 root *allRule[C], values []ID, pool *bitmapPool, exclusions []exclusionRule[C],
 value C, dst *[]ID, metrics *inspectorRuntime, rankedChildren []rankedBitmap,
 buffer *rankedBitmapBuffer,
) {
 result := *dst
 var inlineChecked [1]uint64
'''
(R/'split-index_search.go').write_text(prefix+call+helper+s[start:])
subprocess.run(['gofmt','-w',str(R/'split-index_search.go')],check=True)
