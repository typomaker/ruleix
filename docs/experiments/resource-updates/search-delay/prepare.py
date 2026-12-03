"""Build a disposable, region-instrumented Search/Upsert diagnostic binary."""
import argparse
import hashlib
import json
from pathlib import Path
import re
import shutil
import subprocess

parser=argparse.ArgumentParser(description=__doc__)
parser.add_argument("--revision",help="Git source revision; omit to copy current working Go files")
parser.add_argument("--output",required=True,type=Path)
parser.add_argument("--without-yield",action="store_true")
parser.add_argument("--writer-cpu-labels",action="store_true",help="label writer CPU samples by publication stage")
parser.add_argument("--seconds",type=int,default=25)
args=parser.parse_args()
if args.seconds<1:parser.error("seconds must be positive")
root=Path(subprocess.check_output(["git","rev-parse","--show-toplevel"],text=True).strip())
args.output=args.output.resolve();args.output.mkdir(parents=True,exist_ok=True)
work=args.output/"worktree";binary=args.output/"trace.test"
revision=args.revision or subprocess.check_output(["git","rev-parse","HEAD"],text=True).strip()
subprocess.run(["git","worktree","add","--detach",str(work),revision],check=True)
if not args.revision:
 for path in root.glob("*.go"):shutil.copyfile(path,work/path.name)
metadata={"revision":revision,"working_tree":not bool(args.revision),"without_yield":args.without_yield,
 "source_hashes":{p.name:hashlib.sha256(p.read_bytes()).hexdigest()for p in sorted(work.glob("*.go"))}}
def imports(name,names):
 path=work/name;s=path.read_text()
 if "import ("not in s:
  m=re.search(r'^import ("[^"\n]+")',s,re.M);assert m,name
  s=s[:m.start()]+"import (\n"+m[1]+"\n)"+s[m.end():]
 s=s.replace("import (","import (\n"+"\n".join('"'+n+'"'for n in names)+"\n",1)
 path.write_text(s)
if args.without_yield:
 path=work/"index_inverse_publication.go";s=path.read_text()
 assert s.count("runtime.Gosched()")in (0,1)
 s=s.replace("runtime.Gosched()","")
 s=re.sub(r'^\s*"runtime"\n','\n',s,flags=re.M);path.write_text(s)
for name,names in [("search_batch.go",["context","runtime/trace"]),
 ("builder.go",["runtime/trace"]),("index_mutation.go",["context","runtime/trace"]),
 ("index_inverse_publication.go",["context","runtime/trace"])]:imports(name,names)
path=work/'search_batch.go';s=path.read_text();needle='\tix.mu.RLock()\n\tdefer ix.mu.RUnlock()';assert s.count(needle)==1;s=s.replace(needle,'''testSearch:=trace.StartRegion(context.Background(),"Search")
 defer testSearch.End()
 testWait:=trace.StartRegion(context.Background(),"Search.RLock")
 ix.mu.RLock()
 testWait.End()
 testExecute:=trace.StartRegion(context.Background(),"Search.Execute")
 defer testExecute.End()
 defer ix.mu.RUnlock()''');path.write_text(s)
path=work/'builder.go';s=path.read_text();needle='type Index[C any, ID comparable] struct {';assert s.count(needle)==1;s=s.replace(needle,needle+'\n testSearchPublication *trace.Region');path.write_text(s)
path=work/'index_mutation.go';s=path.read_text();assert s.count('ix.mu.Lock()')==2;s=s.replace('ix.mu.Lock()', '''testWait:=trace.StartRegion(context.Background(),"Writer.RWMutex")
 ix.mu.Lock()
 testWait.End()
 ix.testSearchPublication=trace.StartRegion(context.Background(),"Writer.Publish")''');s=s.replace('m.prepare(ix.writeRoot)','''testPrepare:=trace.StartRegion(context.Background(),"Writer.Prepare")
 m.prepare(ix.writeRoot)
 testPrepare.End()''',1);path.write_text(s)
path=work/'index_inverse_publication.go';s=path.read_text()
assert s.count('ix.mu.Unlock()')==1
s=s.replace('ix.mu.Unlock()','ix.testSearchPublication.End()\n ix.mu.Unlock()',1)
if 'runtime.Gosched()'in s:
 s=s.replace('runtime.Gosched()','testYield:=trace.StartRegion(context.Background(),"Writer.Yield")\n runtime.Gosched()\n testYield.End()')
needle='ix.retainLiveFingerprints(*prepared)';assert s.count(needle)==1
s=s.replace(needle,'testMaintenance:=trace.StartRegion(context.Background(),"Writer.Maintenance")\n defer testMaintenance.End()\n '+needle,1)
path.write_text(s)
path=work/'resource_production_contention_test.go';s=path.read_text();needle='query := productionBenchmarkQuery(100)';assert s.count(needle)==1;s=s.replace(needle,'primeResourceProductionSearch(b,ix,rows,ids)\n '+needle,1);s=s.replace('var beforeMemory, afterMemory runtime.MemStats','stopTrace:=startSearchDelayTrace(b)\n var beforeMemory, afterMemory runtime.MemStats',1);s=s.replace('runtime.ReadMemStats(&afterMemory)','runtime.ReadMemStats(&afterMemory)\n stopTrace()',1);path.write_text(s)
path=work/'resource_production_search_only_test.go';s=path.read_text();s=s.replace('var before, after runtime.MemStats','stopTrace:=startSearchDelayTrace(b)\n var before, after runtime.MemStats',1);s=s.replace('time.Sleep(2 * time.Second)',f'time.Sleep({args.seconds} * time.Second)',1);s=s.replace('stopProfile()','stopProfile()\n stopTrace()',1);path.write_text(s)
helper='package ruleix_test\nimport("os";"path/filepath";"runtime";"runtime/pprof";"runtime/trace";"testing")\nfunc startSearchDelayTrace(b *testing.B) func() {\n directory:=os.Getenv("RULEIX_SEARCH_DELAY_TRACE")\n if directory=="" {return func(){}}\n b.Helper()\n runtime.GC();runtime.GC()\n if err:=os.MkdirAll(directory,0755);err!=nil {b.Fatal(err)}\n write:=func(name string){file,err:=os.Create(filepath.Join(directory,name));if err!=nil{b.Fatal(err)};defer file.Close();if err=pprof.Lookup("allocs").WriteTo(file,0);err!=nil{b.Fatal(err)}}\n write("alloc-before.pprof")\n cpu,err:=os.Create(filepath.Join(directory,"cpu.pprof"));if err!=nil{b.Fatal(err)}\n if err=pprof.StartCPUProfile(cpu);err!=nil{b.Fatal(err)}\n file,err:=os.Create(filepath.Join(directory,"trace.out"));if err!=nil{b.Fatal(err)}\n if err=trace.Start(file);err!=nil{b.Fatal(err)}\n return func(){trace.Stop();pprof.StopCPUProfile();file.Close();cpu.Close();runtime.GC();write("alloc-after.pprof")}\n}\n'
(work/'search_delay_trace_test.go').write_text(helper)
if args.writer_cpu_labels:
 def label(phase):
  return 'ix.testSetWriterPhase("'+phase+'")\n '
 path=work/'index_mutation.go';s=path.read_text()
 assert s.count('defer ix.writers.Unlock()')==2
 s=s.replace('defer ix.writers.Unlock()','defer ix.writers.Unlock()\n defer ix.testSetWriterPhase("")')
 for marker,phase in [('m.prepare(ix.writeRoot)','prepare'),('next := m.visit(original)','publish.visit'),
                      ('handleUpdates, err := planPostingHandles','publish.handle-plan'),
                      ('releaseMutablePreparation(next)','publish.ids'),
                      ('if fingerprints != nil {','publish.handles')]:
  assert marker in s,marker
  s=s.replace(marker,label(phase)+marker,1)
 s=s.replace('ix.testSearchPublication=trace.StartRegion',label('publish')+'ix.testSearchPublication=trace.StartRegion')
 path.write_text(s)
 path=work/'index_prepare.go';s=path.read_text()
 for marker,phase in [('var err error','publish.compile'),('interner := newBitmapInterner()','publish.intern'),
                      ('if options.compilePhysicalAliases {\n\t\tcompileAllEqualityClasses','publish.classes'),
                      ('prepareRuleSearchWith(ix.observedRoot, prepared)','publish.search-metadata')]:
  assert marker in s,marker
  s=s.replace(marker,"if ix.testSearchPublication != nil {"+label(phase)+"}\n "+marker,1)
 path.write_text(s)
 path=work/'index_inverse_publication.go';s=path.read_text().replace('ix.mu.Unlock()',
  label('unlock')+'ix.mu.Unlock()\n '+label('maintenance'),1)
 s=s.replace('ix.testSearchPublication.End()',label('publication-end')+'ix.testSearchPublication.End()',1);path.write_text(s)
 path=work/'builder.go';s=path.read_text().replace('testSearchPublication *trace.Region',
  'testSearchPublication *trace.Region\n testWriterStage *trace.Region',1);path.write_text(s)
 (work/'writer_stage_trace.go').write_text('package ruleix\nimport ("context";"runtime/pprof";"runtime/trace";"strings")\nfunc (ix *Index[C,ID]) testSetWriterPhase(phase string) {\n if ix.testWriterStage!=nil {ix.testWriterStage.End();ix.testWriterStage=nil}\n ctx:=context.Background()\n if phase!="" {\n  ctx=pprof.WithLabels(ctx,pprof.Labels("ruleix.writer",phase))\n  if strings.HasPrefix(phase,"publish.") {ix.testWriterStage=trace.StartRegion(ctx,"Writer.Stage."+phase)}\n }\n pprof.SetGoroutineLabels(ctx)\n}\n')
 metadata['writer_cpu_labels']=True
changed=['search_batch.go','builder.go','index_mutation.go','index_inverse_publication.go',
 'resource_production_contention_test.go','resource_production_search_only_test.go','search_delay_trace_test.go']
if args.writer_cpu_labels:changed.extend(['index_prepare.go','writer_stage_trace.go'])
subprocess.run(['gofmt','-w',*changed],cwd=work,check=True)
subprocess.run(['go','test','-c','-o',str(binary)],cwd=work,check=True)
metadata['binary_sha256']=hashlib.sha256(binary.read_bytes()).hexdigest()
metadata['go']=subprocess.check_output(['go','version'],text=True).strip()
metadata['seconds']=args.seconds
(args.output/'metadata.json').write_text(json.dumps(metadata,indent=2)+'\n')
print(binary)
