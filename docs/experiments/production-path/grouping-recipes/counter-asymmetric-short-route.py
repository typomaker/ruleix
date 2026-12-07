import fcntl,json,shutil,subprocess
from pathlib import Path
R=Path('/private/tmp/ruleix-production-path');r=R/'grouping-asymmetric-clean';out=r/'short-route-counter';out.mkdir()
fixture='''package ruleix
import("cmp";"fmt";"testing")
type shortRouteCondition [7]int
func TestGroupingShortMissRoute(t *testing.T){
 var calls []int
 get:=func(field int) Getter[shortRouteCondition,int]{return func(v shortRouteCondition)(int,bool){calls=append(calls,field);return v[field],field!=2||v[6]&1==0}}
 schema:=All(Include(get(0)),Include(get(1)),Between(get(2),get(3),cmp.Compare[int]),Between(get(4),get(5),cmp.Compare[int]))
 data:=make([]shortRouteCondition,128*8);ids:=make([]int,len(data));for i:=range data{a,bound:=i/8,i%8;data[i]=shortRouteCondition{a,a%2,bound,100+bound,bound,100+bound,2};ids[i]=i}
 index,err:=New[shortRouteCondition,int](schema).Build(Zip(data,ids));if err!=nil{t.Fatal(err)}
 root:=index.root.(*allRule[shortRouteCondition]);if root.shortBatchAnchor==0||!root.narrowMaskPrepared{t.Fatal("wrong Build capability")}
 values:=make([]shortRouteCondition,5);for i:=range values{values[i]=shortRouteCondition{-1,0,50,50,50,50,0}}
 for _,diagnostic:=range []bool{false,true}{
  found:=make([][]int,5);for i:=range found{found[i]=[]int{-1}};calls=nil;shortCalls,groupPrepareCalls=0,0;var work batchWork
  var matched bool;if diagnostic{matched=index.searchBatch(values,found,batchTyped,&work)}else{matched=index.Search(values,found)}
  if matched||shortCalls!=1||groupPrepareCalls!=0||work.groups!=0||work.fallbackOffers!=0{t.Fatal("unexpected route",matched,shortCalls,groupPrepareCalls,work)}
  if fmt.Sprint(calls)!="[0 0 0 0 0]"{t.Fatal("getter trace",calls)}
  for _,row:=range found{if len(row)!=1||row[0]!=-1{t.Fatal("destination changed",found)}}
  t.Logf("diagnostic=%v short=%d grouping=%d getters=%v prefix=%v matched=%v",diagnostic,shortCalls,groupPrepareCalls,calls,found,matched)
 }
}
'''
(out/'fixture.json').write_text(json.dumps({'fixture':fixture,'purpose':'Untimed routing proof for the exact Source8/Width5/anchor shape. Public Search and its diagnostic-equivalent call both use the short kernel; the newly changed grouping helper is not reached. Independent empty-output/prefix/bool and getter assertions. No latency claim from instrumented code.'})+'\n')
with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
 fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
 for v in ['baseline','candidate']:
  src=out/(v+'-source');src.mkdir()
  for p in (r/'pair'/(v+'-src')).iterdir():
   if p.suffix=='.go' and not p.name.endswith('_test.go') or p.name in ['go.mod','go.sum']:shutil.copyfile(p,src/p.name)
  p=src/'batch_short.go';s=p.read_text();needle='anchor := int(root.shortBatchAnchor) - 1';assert needle in s;p.write_text(s.replace(needle,'shortCalls++\n\t'+needle))
  if v=='candidate':
   p=src/'batch_posting_groups.go';s=p.read_text();needle='count := 1';assert needle in s;p.write_text(s.replace(needle,'groupPrepareCalls++\n\t'+needle,1))
  (src/'route_probe.go').write_text('package ruleix\nvar shortCalls,groupPrepareCalls int\n')
  (src/'route_probe_test.go').write_text(fixture)
  with open(out/(v+'.txt'),'w') as stream:subprocess.run(['go','-C',str(src),'test','-count=1','-v','-run','^TestGroupingShortMissRoute$'],stdout=stream,stderr=subprocess.STDOUT,check=True)
print('PUBLIC AND DIAGNOSTIC SHORT ROUTES PROVED; GROUPING NOT REACHED',flush=True)
