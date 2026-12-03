import subprocess,shutil,os
from pathlib import Path
import argparse
parser=argparse.ArgumentParser(description="Compare test-only kernel work and native container counts")
parser.add_argument("--before",required=True)
parser.add_argument("--after",required=True)
parser.add_argument("--output",required=True,type=Path)
args=parser.parse_args()
root=Path(subprocess.check_output(['git','rev-parse','--show-toplevel'],text=True).strip())
out=args.output.resolve();out.mkdir(parents=True,exist_ok=True)
before=out/'before-worktree';after=out/'after-worktree'
for directory,revision in [(before,args.before),(after,args.after)]:
 subprocess.run(['git','worktree','add','--detach',str(directory),revision],cwd=root,check=True)
bridge='''package ruleix
import ("fmt";"strings";"github.com/RoaringBitmap/roaring/v2")
func(ix *Index[C,ID]) TestAggregateRuntimeWork(query C) string {
 var out strings.Builder
 counters:=&allExecutionCounters{}
 attachIdentityABCounters(ix.root,counters)
 var ids []ID
 ix.SearchOne(query,&ids)
 attachIdentityABCounters(ix.root,nil)
 fmt.Fprintf(&out,"matches=%d counters=%+v\\n",len(ids),*counters)
 if all,ok:=ix.root.(*allRule[C]);ok {
  fmt.Fprintf(&out,"children=%d classes=%d groups=%v\\n",len(all.children),all.equalityClassCount,all.sharedWildcardGroups)
  for n,child:=range all.children {
   if e,ok:=child.(cardinalityEstimator[C]);ok {fmt.Fprintf(&out,"child %d %T estimate=%d\\n",n,child,e.estimateCardinality(query))}
  }
 }
 ordinal:=0
 _=visitPostingOwners(ix.writeRoot,func(rule Rule[C]) error {
  if source,ok:=rule.(interface{visitMutationBitmaps(func(*roaring.Bitmap))});ok {
   seen:=make(map[*roaring.Bitmap]bool);var arrays,bitmaps,runs uint64
   source.visitMutationBitmaps(func(b *roaring.Bitmap){if b==nil||seen[b]{return};seen[b]=true;s:=b.Stats();arrays+=s.ArrayContainers;bitmaps+=s.BitmapContainers;runs+=s.RunContainers})
   fmt.Fprintf(&out,"native %d %T arrays=%d bitmaps=%d runs=%d\\n",ordinal,rule,arrays,bitmaps,runs)
  }
  ordinal++;return nil
 })
 return out.String()
}
'''
for version,directory in [('before',before),('after',after)]:
 for name in ['resource_production_search_only_test.go','resource_production_search_prime_test.go']:
  shutil.copyfile(root/name,directory/name)
 path=directory/'resource_production_search_prime_test.go';s=path.read_text().replace('"os"','"os"\n"fmt"')
 pos=s.rfind('}')
 s=s[:pos]+'''query:=productionBenchmarkQuery(100)
 query.customerUUID=&[16]byte{255}
 fmt.Print("AGGREGATE DIAGNOSTIC\\n",ix.TestAggregateRuntimeWork(query))
'''+s[pos:];path.write_text(s)
 (directory/'aggregate_runtime_diagnostic_test.go').write_text(bridge)
 subprocess.run(['gofmt','-w','resource_production_search_prime_test.go','aggregate_runtime_diagnostic_test.go'],cwd=directory,check=True)
 subprocess.run(['go','test','-c','-o',str(out/(version+'.test'))],cwd=directory,check=True)
for version in ['before','after']:
 env=dict(os.environ,GOMAXPROCS='4',RULEIX_RESOURCE_SIZE='5000000',RULEIX_RESOURCE_PRIME_UPDATES='1')
 result=subprocess.run([str(out/(version+'.test')),'-test.run=^$','-test.bench=^BenchmarkResourceProductionSearchOnly$/^5000000$/^default$','-test.benchtime=1x'],cwd=root,env=env,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,check=True)
 (out/(version+'.txt')).write_text(result.stdout)
 print('Diagnostic complete',version,flush=True)
