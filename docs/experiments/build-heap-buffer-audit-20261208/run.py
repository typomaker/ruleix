import fcntl,hashlib,importlib.util,io,json,os,subprocess,tarfile,time
from pathlib import Path
R=Path('/private/tmp/ruleix-build-heap-audit-20261208');REPO=Path('/Users/albertsultanov/Project/ruleix');PIN=subprocess.check_output(['git','rev-parse','HEAD'],cwd=REPO,text=True).strip();OLD=Path('/private/tmp/ruleix-release-fixed-20261208/pair/candidate-src')
spec=importlib.util.spec_from_file_location('public',REPO/'docs/experiments/public-production/run.py');public=importlib.util.module_from_spec(spec);spec.loader.exec_module(public)
env=dict(os.environ,GOMAXPROCS='1',GOGC='100',RULEIX_PRODUCTION_DUMP=str(REPO/'.codex/data/production-dump.json'));assert public.digest(Path(env['RULEIX_PRODUCTION_DUMP']))==public.EXPECTED_DUMP
names=[n for n in public.git('ls-tree','--name-only',PIN).decode().splitlines() if n.endswith('.go') and not n.endswith('_test.go')];source=R/'source';source.mkdir();blob=public.git('archive',PIN,*names,'go.mod','go.sum')
with tarfile.open(fileobj=io.BytesIO(blob)) as bundle:bundle.extractall(source,filter='data')
for n in public.FIXTURES+['heap_probe_test.go']:(source/n).write_bytes((OLD/n).read_bytes())
(source/'build_profile_test.go').write_bytes((R/'build_profile_test.go').read_bytes())
meta={'revision':PIN,'production_sha256':{n:public.digest(source/n) for n in names},'fixture_sha256':{p.name:public.digest(p) for p in source.glob('*_test.go')},'dump_sha256':public.EXPECTED_DUMP,'method':'MemProfileRate1, before/after profile differences after two GCs. Old index kept alive during post-rebuild profile. Diagnostic only; normal-rate peak baseline is release-fixed comparison.'};binary=R/'audit.test';records=[]
with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
 fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
 records.append(public.run(['go','-C',str(source),'test','-c','-o',str(binary)],R/'build.txt',env));meta['binary_sha256']=public.digest(binary);meta['go']=subprocess.check_output(['go','version'],text=True).strip();(R/'prepared.json').write_text(json.dumps(meta)+'\n')
 for mode in ['cold','clean-rebuild']:
  print('START',mode,flush=True);d=R/mode;d.mkdir();cmd=[str(binary),'-test.run=^TestBuildHeapAudit$','-test.v','-test.count=1','-test.memprofilerate=1'];records.append(public.run(cmd,d/'profile-run.txt',dict(env,RULEIX_HEAP_AUDIT_MODE=mode,RULEIX_HEAP_AUDIT_DIR=str(d))))
  for kind in ['alloc_space','alloc_objects','inuse_space']:
   cmd=['go','tool','pprof','-top','-nodecount=60','-nodefraction=0','-unit='+('count' if kind=='alloc_objects' else 'bytes'),'-sample_index='+kind,'-base='+str(d/'before.mem'),'-focus=github.com/typomaker/ruleix.*buildIndex',str(binary),str(d/'after.mem')];records.append(public.run(cmd,d/(kind+'-top.txt'),env))
  for fn in ['compileAllEqualityClasses','internSourceWithFingerprint','buildIndexPhysicalAliases','newEqualityIndex','packNativeBlock']:
   cmd=['go','tool','pprof','-alloc_space','-base='+str(d/'before.mem'),'-list='+fn,str(binary),str(d/'after.mem')];records.append(public.run(cmd,d/('source-'+fn+'.txt'),env))
  print('DONE',mode,flush=True)
 (R/'commands.json').write_text(json.dumps(records)+'\n')
print('DONE audit profiles',flush=True)
