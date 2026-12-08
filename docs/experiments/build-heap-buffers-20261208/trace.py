import fcntl,hashlib,importlib.util,json,os,shutil,subprocess
from pathlib import Path
R=Path('/private/tmp/ruleix-build-heap-experiments-20261208');REPO=Path('/Users/albertsultanov/Project/ruleix');d=R/'candidate2-trace';d.mkdir();source=d/'trace-source';shutil.copytree(R/'candidate1/pair/candidate-src',source)
p=source/'eq.go';s=p.read_text();needle='\t\treturn\n\t}\n\tif len(s.small) < equalityArrayLimit {';assert s.count(needle)==1;s=s.replace(needle,'\t\theapSmallTraceAcquire(cap(s.small))\n'+needle,1)
for value in ['id','0']:
 needle='s.small = append(s.small, '+value+')';assert s.count(needle)==1
 replacement='oldCapacity := cap(s.small)\n\t\t\t'+needle+'\n\t\t\tif cap(s.small) != oldCapacity {heapSmallTraceAcquire(cap(s.small));heapSmallTraceRelease(oldCapacity)}'
 s=s.replace(needle,replacement)
needle='\ts.bits.Add(id)\n\ts.small = nil';assert s.count(needle)==1;s=s.replace(needle,'\ts.bits.Add(id)\n\theapSmallTraceRelease(cap(s.small))\n\ts.small = nil');p.write_text(s)
for original,name in [('small_trace.go.txt','small_trace.go'),('small_trace_test.go.txt','small_trace_test.go')]:shutil.copyfile(R/original,source/name)
subprocess.run(['gofmt','-w',str(p),str(source/'small_trace.go'),str(source/'small_trace_test.go')],check=True)
spec=importlib.util.spec_from_file_location('public',REPO/'docs/experiments/public-production/run.py');public=importlib.util.module_from_spec(spec);spec.loader.exec_module(public);env=dict(os.environ,GOMAXPROCS='1',GOGC='100',RULEIX_PRODUCTION_DUMP=str(REPO/'.codex/data/production-dump.json'));records=[]
with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
 fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB);records.append(public.run(['go','-C',str(source),'test','-c','-o',str(d/'trace.test')],d/'build.txt',env));records.append(public.run([str(d/'trace.test'),'-test.run=^TestProductionSmallBufferTrace$','-test.v'],d/'run.txt',env))
(d/'metadata.json').write_text(json.dumps({'diagnostic':'Counter simulation only; production algorithm unchanged, eq.go instrumented for logical allocation/release events. Not a performance/heap acceptance run. Models start empty each Build.','production_sha256':{p.name:public.digest(p) for p in source.glob('*.go') if not p.name.endswith('_test.go')},'records':records})+'\n')
