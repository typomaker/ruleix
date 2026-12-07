import fcntl,importlib.util,json,os,subprocess
from pathlib import Path
R=Path('/private/tmp/ruleix-build-heap-audit-20261208');REPO=Path('/Users/albertsultanov/Project/ruleix');binary=R/'audit.test';spec=importlib.util.spec_from_file_location('public',REPO/'docs/experiments/public-production/run.py');public=importlib.util.module_from_spec(spec);spec.loader.exec_module(public);env=dict(os.environ,GOMAXPROCS='1',GOGC='100',RULEIX_PRODUCTION_DUMP=str(REPO/'.codex/data/production-dump.json'));records=[]
assert public.digest(binary)==json.loads((R/'prepared.json').read_text())['binary_sha256']
with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
 fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
 for mode in ['cold','clean-rebuild']:
  d=R/mode
  if mode=='clean-rebuild':
   d.mkdir();records.append(public.run([str(binary),'-test.run=^TestBuildHeapAudit$','-test.v','-test.count=1','-test.memprofilerate=1'],d/'profile-run.txt',dict(env,RULEIX_HEAP_AUDIT_MODE=mode,RULEIX_HEAP_AUDIT_DIR=str(d))))
   for kind in ['alloc_space','alloc_objects','inuse_space']:
    records.append(public.run(['go','tool','pprof','-top','-nodecount=60','-nodefraction=0','-unit='+('count' if kind=='alloc_objects' else 'bytes'),'-sample_index='+kind,'-base='+str(d/'before.mem'),'-focus=github.com/typomaker/ruleix.*buildIndex',str(binary),str(d/'after.mem')],d/(kind+'-top.txt'),env))
  for label,fn in [('equality-insert','equalityIndex.*add'),('equality-state','eqRule.*newState'),('classes','compileAllEqualityClasses'),('builder','buildIndexPhysicalAliases'),('native-pack','packNativeBlock')]:
   target=d/('detail-'+label+'.txt');cmd=['go','tool','pprof','-alloc_space','-base='+str(d/'before.mem'),'-list='+fn,str(binary),str(d/'after.mem')]
   try:records.append(public.run(cmd,target,env))
   except subprocess.CalledProcessError as e:
    if e.returncode==2 and 'no matches found' in target.read_text():records.append({'command':cmd,'exit_code':2,'output':target.name,'meaning':'No matching retained allocation stack; optional source listing, not a profiling failure.'})
    else:raise
  print('DONE',mode,flush=True)
 (R/'resume-commands.json').write_text(json.dumps(records)+'\n')
print('DONE audit profiling',flush=True)
