import fcntl,hashlib,json,re,shutil,subprocess,sys
from pathlib import Path
phase=sys.argv[1];r=Path('/private/tmp/ruleix-production-path')/phase/'pair';out=r.parent/(sys.argv[2] if len(sys.argv)>2 else 'counter');out.mkdir()
fixture='''package ruleix
import("cmp";"testing";"fmt";"crypto/sha256")
func TestRedundantGroupingCounter(t *testing.T){
for _,mode:=range []string{"single","two","two-contiguous","three-contiguous","unique","nil","tail","eq-miss","range-miss","late","all-nil"}{
 var log []int
 get:=func(field int)Getter[[5]int,int]{return func(v [5]int)(int,bool){log=append(log,v[4]*8+field);return v[field],true}}
 schema:=All(Include(get(0)),Include(get(1)),Between(get(2),get(3),cmp.Compare[int]))
 data:=make([][5]int,0,1024);for a:=0;a<128;a++{n:=2;if mode=="late"&&a!=0{n=80};for s:=0;s<n;s++{bound:=(a*2+s)%16;data=append(data,[5]int{a,0,bound,1000+bound,0})}}
 external:=make([]int,len(data));for i:=range external{external[i]=i}
 index,err:=New[[5]int,int](schema).Build(Zip(data,external));if err!=nil{t.Fatal(err)}
 values:=make([][5]int,128);found:=make([][]int,len(values))
 for i:=range values{a:=i;if mode=="single"||mode=="tail"{a=0};if mode=="two"{a=i%2};if mode=="two-contiguous"{a=i*2/128};if mode=="three-contiguous"{a=i*3/128};if mode=="tail"&&i==127{a=1};if mode=="nil"&&i%3==0||mode=="all-nil"{a=-1};q:=[5]int{a,0,128,1000,i};if mode=="range-miss"{q[2]=-1};if mode=="eq-miss"{if i==0{q[2]=-1}else{q[1]=-1}};values[i]=q;found[i]=[]int{-1}}
 log=nil;var work batchWork
 matched:=index.searchBatch(values,found,batchTyped,&work);anyMatch:=false
 for row,q:=range values{want:=[]int{-1};for id,s:=range data{if s[0]==q[0]&&s[1]==q[1]&&s[2]<=q[2]&&q[3]<=s[3]{want=append(want,id);anyMatch=true}};if fmt.Sprint(want)!=fmt.Sprint(found[row]){t.Fatal("scalar mismatch")}}
 if matched!=anyMatch{t.Fatal("wrong bool")}
 t.Logf("MODE=%s visited=%d pointer=%d links=%d getters=%d trace=%x output=%x matched=%v",mode,work.keyCaptures,work.keyComparisons,work.candidateChecks,len(log),sha256.Sum256([]byte(fmt.Sprint(log))),sha256.Sum256([]byte(fmt.Sprint(found))),matched)
}}
'''
(out/'fixture.json').write_text(json.dumps({'fixture':fixture,'order_test':Path('batch_grouping_order_test.go').read_text(),'instrumentation':'Diagnostic-only existing batchWork fields: visited counts grouping outer/inner input scans and linked-row materialization, pointer counts posting identity comparisons; all getter traces/output/scalar checks are untimed.'})+'\n')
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
   chunk=chunk.replace('for row, current := range postings {','for row, current := range postings {\nif work != nil {work.keyCaptures++}')
   chunk=chunk.replace('if current != posting {','if work != nil {work.keyComparisons++}\nif current != posting {')
  p.write_text(s[:start]+chunk+s[end:])
  if v=='candidate':
   p=src/'batch_posting_groups.go';s=p.read_text()
   s=s.replace('for row := start + 1; row < len(postings); row++ {','for row := start + 1; row < len(postings); row++ {\nif work != nil {work.keyCaptures++}')
   for needle in ['if posting == first {','if posting != last {','if postings[int(heads[group])-1] == posting {']:
    assert needle in s,needle;s=s.replace(needle,'if work != nil {work.keyComparisons++}\n'+needle)
   needle='for node := head; node != 0; node = next[int(node)-1] {';assert needle in s;s=s.replace(needle,needle+'\nif work != nil {work.keyCaptures++;work.candidateChecks++}')
   if 'batch_posting_pair.go' in [p.name for p in src.iterdir()]:
    s=s.replace('head := uint8(scratch.rows[len(values)-1] + 1)', 'if work != nil {work.keyCaptures++}\nhead := uint8(scratch.rows[len(values)-1] + 1)')
    s=s.replace('for at := len(values) - 2; at >= secondAt; at-- {', 'for at := len(values) - 2; at >= secondAt; at-- {\nif work != nil {work.keyCaptures++}')
   if 'secondTail :=' in s:
    s=s.replace('left, hi = left+1, hi-1 {','left, hi = left+1, hi-1 {\nif work != nil {work.keyCaptures+=2}')
    s=s.replace('count := copy(scratch.rows[:], scratch.rows[secondAt:len(values)])','count := copy(scratch.rows[:], scratch.rows[secondAt:len(values)])\nif work != nil {work.keyCaptures+=uint64(count)}')
    s=s.replace('for node := next[int(secondTail)-1]; node != 0; node = next[int(node)-1] {','for node := next[int(secondTail)-1]; node != 0; node = next[int(node)-1] {\nif work != nil {work.keyCaptures++;work.candidateChecks++}')
   p.write_text(s)
   pairfile=src/'batch_posting_pair.go'
   if pairfile.exists():
    s=pairfile.read_text().replace('for row := start + 1; row < len(postings); row++ {','for row := start + 1; row < len(postings); row++ {\nif work != nil {work.keyCaptures++}')
    s=s.replace('switch posting {','switch {').replace('case first:', 'case groupingIdentityForTest(work, posting, first):').replace('case second:', 'case groupingIdentityForTest(work, posting, second):')
    s=s.replace('left, hi = left+1, hi-1 {','left, hi = left+1, hi-1 {\nif work != nil {work.keyCaptures+=2}')
    pairfile.write_text(s)
    (src/'probe.go').write_text('package ruleix\nfunc groupingIdentityForTest(work *batchWork, a,b *equalitySet)bool{if work!=nil{work.keyComparisons++};return a==b}\n')
  shutil.copyfile('batch_grouping_order_test.go',src/'grouping_order_test.go')
  (src/'counter_test.go').write_text(fixture)
  with open(out/(v+'.txt'),'w') as stream:subprocess.run(['go','-C',str(src),'test','-count=1','-v','-run','^TestRedundantGrouping(Counter|PreservesGetterOrder)$'],stdout=stream,stderr=subprocess.STDOUT,check=True)
  rows={}
  for line in (out/(v+'.txt')).read_text().splitlines():
   if 'MODE=' not in line:continue
   fields=dict(x.split('=',1) for x in line.split() if '=' in x);rows[fields['MODE']]=fields
  assert len(rows)==11;parsed[v]=rows
 for mode,a in parsed['baseline'].items():
  b=parsed['candidate'][mode]
  assert all(a[k]==b[k] for k in ['getters','trace','output','matched']),mode
 (out/'comparison.json').write_text(json.dumps(parsed,indent=2)+'\n')
print('All getter traces, scalar outputs and bools agree',flush=True)
