import ast,fcntl,json,shutil,subprocess,sys
from pathlib import Path
R=Path('/private/tmp/ruleix-production-path');phase=sys.argv[1];r=R/phase/'pair';out=r.parent/'counter-boundary';out.mkdir()
tree=ast.parse((R/'counter-group.py').read_text());fixture=next(n.value.value for n in tree.body if isinstance(n,ast.Assign) and any(isinstance(t,ast.Name) and t.id=='fixture' for t in n.targets))
fixture=fixture.replace('"all-nil"}{','"all-nil","g3-64","g4-64","g5-64","g7-64","g8-64","g9-64","g15-64","g15-contiguous"}{')
fixture=fixture.replace('values:=make([][5]int,128);','width:=128;if mode=="g3-64"||mode=="g4-64"||mode=="g5-64"||mode=="g7-64"||mode=="g8-64"||mode=="g9-64"||mode=="g15-64"{width=64};values:=make([][5]int,width);')
fixture=fixture.replace('a:=i;if mode=="single"','a:=i;switch mode{case "g3-64":a=i%3;case "g4-64":a=i%4;case "g5-64":a=i%5;case "g7-64":a=i%7;case "g8-64":a=i%8;case "g9-64":a=i%9;case "g15-64":a=i%15;case "g15-contiguous":a=i*15/width};if mode=="single"')
fixture=fixture.replace('links=%d getters=%d','flags=%d descriptors=%d peak=%d getters=%d').replace('work.candidateChecks,len(log),','groupingFlagWritesForTest,work.candidateChecks,work.peakScratchBytes,len(log),').replace('matched:=index.searchBatch(values,found,batchTyped,&work);','groupingFlagWritesForTest=0;groupingWorkForTest=&work;matched:=index.searchBatch(values,found,batchTyped,&work);groupingWorkForTest=nil;')
(out/'fixture.json').write_text(json.dumps({'fixture':fixture,'order_test':Path('batch_grouping_order_test.go').read_text(),'instrumentation':'Untimed visits include prefix, probe, legacy suffix, scatter and row-end tag construction. Output descriptor consumption is counted separately. Flag writes include whole-buffer clears and individual stores. Pointer comparisons include probes. Descriptors count only the compact hash output loop. Peak counts fixed live scratch, excluding Go ABI frames. No getter is replayed.'})+'\n')
parsed={}
with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
 fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
 for v in ['baseline','candidate']:
  src=out/(v+'-source');src.mkdir()
  for p in (r/(v+'-src')).iterdir():
   if p.suffix=='.go' and not p.name.endswith('_test.go') or p.name in ['go.mod','go.sum']:shutil.copyfile(p,src/p.name)
  p=src/'search_batch.go';s=p.read_text();start=s.index('func (ix *Index[C, ID]) searchBatchChunk');end=s.index('// Only exact equality',start);chunk=s[start:end]
  if v=='baseline':
   chunk=chunk.replace('for first := range values {','for first := range values {\nif work != nil {work.keyCaptures++}')
   chunk=chunk.replace('for i := first; i < len(values); i++ {','for i := first; i < len(values); i++ {\nif work != nil {work.keyCaptures++;if !used[i] {work.keyComparisons++}}')
  else:
   chunk=chunk.replace('for first := range values {','for first := range values {\nif work != nil {work.keyCaptures++}')
   chunk=chunk.replace('for i := first; i < len(values); i++ {','for i := first; i < len(values); i++ {\nif work != nil {work.keyCaptures++;if !used[i] {work.keyComparisons++}}')
   chunk=chunk.replace('for _, posting := range postings[:groups] {','for _, posting := range postings[:groups] {\nif work != nil {work.candidateChecks++}')
  chunk=chunk.replace('firstPosting = postings[firstRow]','firstPosting = postings[firstRow]\nif work!=nil {work.keyCaptures++}')
  chunk=chunk.replace('clear(scratch.used[:])','clear(scratch.used[:])\ngroupingFlagWritesForTest+=batchWidth')
  chunk=chunk.replace('used[i], rows[n] = true, i','used[i], rows[n] = true, i\ngroupingFlagWritesForTest++')
  p.write_text(s[:start]+chunk+s[end:])
  if v=='candidate':
   p=src/'batch_posting_groups.go';s=p.read_text()
   for needle in ['for row := firstRow + 1; row < len(postings); row++ {','for i := row + 1; i < len(postings); i++ {','for row := secondRow + 1; row < len(postings); row++ {','for sample := range seen {','for row := start + 1; row < len(postings); row++ {','for row := start; row < len(postings); row++ {','for _, end := range table[:groups+1] {']:
    assert needle in s,needle;s=s.replace(needle,needle+'\nif groupingWorkForTest!=nil {groupingWorkForTest.keyCaptures++}')
   for needle in ['same := postings[i] == first','if posting == prior {','if posting == first {','if posting != last {','if postings[int(code)] == posting {']:
    assert needle in s,needle;s=s.replace(needle,'if groupingWorkForTest!=nil {groupingWorkForTest.keyComparisons++}\n'+needle)
   s=s.replace('seen[0], seen[1] = postings[firstRow], postings[secondRow]','seen[0], seen[1] = postings[firstRow], postings[secondRow]\nif groupingWorkForTest!=nil {groupingWorkForTest.keyCaptures+=2}')
   s=s.replace('rows[0] |= count << batchGroupRowBits','rows[0] |= count << batchGroupRowBits\nif work!=nil {work.keyCaptures++}')
   for mark in ['rows[0], used[firstRow] = firstRow, true','used[row] = true','used[row] = false','used[i] = same']:
    assert mark in s,mark;s=s.replace(mark,mark+'\ngroupingFlagWritesForTest++')
   p.write_text(s)
  (src/'probe.go').write_text('package ruleix\nvar groupingWorkForTest *batchWork\nvar groupingFlagWritesForTest uint64\n')
  shutil.copyfile('batch_grouping_order_test.go',src/'grouping_order_test.go');(src/'counter_test.go').write_text(fixture)
  with open(out/(v+'.txt'),'w') as stream:subprocess.run(['go','-C',str(src),'test','-count=1','-v','-run','^TestRedundantGrouping(Counter|PreservesGetterOrder)$'],stdout=stream,stderr=subprocess.STDOUT,check=True)
  rows={}
  for line in (out/(v+'.txt')).read_text().splitlines():
   if 'MODE=' not in line:continue
   fields=dict(x.split('=',1) for x in line.split() if '=' in x);rows[fields['MODE']]=fields
  assert len(rows)==19;parsed[v]=rows
 for mode,a in parsed['baseline'].items():
  b=parsed['candidate'][mode];assert all(a[k]==b[k] for k in ['getters','trace','output','matched']),mode
 (out/'comparison.json').write_text(json.dumps(parsed,indent=2)+'\n')
print('All scalar outputs, getter traces, counts and bool agree',flush=True)
