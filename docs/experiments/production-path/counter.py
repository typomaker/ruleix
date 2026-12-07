import fcntl,subprocess,sys,json
from pathlib import Path
phase=sys.argv[1];r=Path('/private/tmp/ruleix-production-path')/phase/'pair'
fixture='''package ruleix
import("testing";"github.com/RoaringBitmap/roaring/v2")
func TestRedundantEqCounter(t *testing.T){
for _,mode:=range []string{"repeat","alternating","distinct","missing"}{
 reads,keys:=0,0
 r:=&eqRule[[2]int,int,int]{get:func(v [2]int)(int,bool){reads++;return v[0],v[1]!=0},wildcard:roaring.New(),values:newEqualityIndex[int](128),encode:func(v int,_ equalityQuantizer)int{keys++;return v}}
 for i:=range 128{r.values.add(i,uint32(i%32))}
 q:=make([][2]int,100);rows:=make([]int,100);masks:=make([]uint64,100);ids:=make([]uint32,32)
 for i:=range ids{ids[i]=uint32(i)}
 for i:=range q{k:=3;if mode=="alternating"{k=i%2};if mode=="distinct"{k=i};q[i]=[2]int{k,1};if mode=="missing"{q[i][1]=0};rows[i]=i;masks[i]=^uint64(0)>>32}
 r.applyBatchMasks(q,rows,ids,masks,nil)
 t.Logf("%s endpoint_reads=%d key_encodes_and_lookups=%d",mode,reads,keys)
}}
'''
(r.parent/'counter-source.json').write_text(json.dumps({'fixture':fixture})+'\n')
with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
 fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
 for v in ['baseline','candidate']:
  src=r/(v+'-src');p=src/'redundant_counter_test.go';p.write_text(fixture)
  with open(r.parent/(v+'-counter.txt'),'w') as out:subprocess.run(['go','-C',str(src),'test','-count=1','-v','-run','^TestRedundantEqCounter$'],stdout=out,stderr=subprocess.STDOUT,check=True)
  p.unlink()
