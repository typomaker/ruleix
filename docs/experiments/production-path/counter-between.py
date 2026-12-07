import fcntl,subprocess,sys,json,shutil
from pathlib import Path
phase=sys.argv[1];r=Path('/private/tmp/ruleix-production-path')/phase/'pair';out=r.parent/'counter';out.mkdir()
fixture='''package ruleix
import("cmp";"testing")
func TestRedundantBetweenCounter(t *testing.T){
for _,mode:=range []string{"repeat","oldclass-repeat","distinct","same-boundary","empty","mixed"}{
 reads:=0
 schema:=All(Include(func(v [4]int)(int,bool){return v[0],true}),Include(func(v [4]int)(int,bool){return v[1],true}),Between(func(v [4]int)(int,bool){reads++;return v[2],true},func(v [4]int)(int,bool){reads++;return v[3],true},cmp.Compare[int]))
 data:=make([][4]int,1024);external:=make([]int,len(data));for i:=range data{data[i]=[4]int{i/32,0,4*(i%32),1000+4*(i%32)};external[i]=i}
 index,err:=New[[4]int,int](schema).Build(Zip(data,external));if err!=nil{t.Fatal(err)}
 r:=index.root.(*allRule[[4]int]).children[2].(*smallBetweenRule[[4]int,int])
 q:=make([][4]int,100);rows:=make([]int,100);masks:=make([]uint64,100);ids:=make([]uint32,32)
 for i:=range ids{ids[i]=uint32(i)}
 for i:=range q{v:=[4]int{0,0,128,1000};switch mode{case "oldclass-repeat":if i<16{v[2],v[3]=i*4,1000+i*4}else{v[2],v[3]=0,1000};case "distinct":v[2],v[3]=i,1000+i;case "same-boundary":v[2],v[3]=64+i%3,1001+i%3;case "empty":v[2]=-1;case "mixed":if i%2==0{v[2]=-1}};q[i]=v;rows[i]=i;masks[i]=^uint64(0)>>32}
 reads=0;var work batchWork
 r.applyBatchMasks(q,rows,ids,masks,&work)
 for i,v:=range q{var want uint64;for slot:=range 32{if slot*4<=v[2]&&v[3]<=1000+slot*4{want|=1<<slot}};if masks[i]!=want{t.Fatal("mask mismatch")}}
 t.Logf("%s endpoint_reads=%d class_comparisons=%d mask_evaluations=%d",mode,reads,work.keyComparisons,work.maskEvaluations)
}}
'''
(out/'fixture.json').write_text(json.dumps({'fixture':fixture,'instrumentation':'Increment existing batchWork.keyComparisons inside the Between class-key loop only; diagnostics are not timed binaries.'})+'\n')
with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
 fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
 for v in ['baseline','candidate']:
  src=out/(v+'-source');src.mkdir()
  for p in (r/(v+'-src')).iterdir():
   if p.suffix=='.go' and not p.name.endswith('_test.go') or p.name in ['go.mod','go.sum']:shutil.copyfile(p,src/p.name)
  p=src/'batch_typed.go';s=p.read_text();start=s.index('func (r *smallBetweenRule[T, V]) applyBatchMasks');end=s.index('func (r *smallBetweenRule[T, V]) batchBoundaryKey',start);chunk=s[start:end];needle='for ; class >= 0; class-- {';assert chunk.count(needle)==1;chunk=chunk.replace(needle,needle+'\nif work != nil {work.keyComparisons++}');p.write_text(s[:start]+chunk+s[end:])
  (src/'counter_test.go').write_text(fixture)
  with open(out/(v+'.txt'),'w') as stream:subprocess.run(['go','-C',str(src),'test','-count=1','-v','-run','^TestRedundantBetweenCounter$'],stdout=stream,stderr=subprocess.STDOUT,check=True)
