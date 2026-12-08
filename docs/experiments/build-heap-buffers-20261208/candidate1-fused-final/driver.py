import fcntl,hashlib,importlib.util,json,os,subprocess,sys,time
from pathlib import Path
R=Path('/private/tmp/ruleix-build-heap-experiments-20261208/candidate1-fused-final');REPO=Path(os.environ.get('RULEIX_COMPARISON_REPO','/Users/albertsultanov/Project/ruleix'));BASE='efb93196d6fe0821179d0a27a93c1406b7998738';MAIN='efb93196d6fe0821179d0a27a93c1406b7998738'
spec=importlib.util.spec_from_file_location('release_compare',REPO/'docs/experiments/release-v0101-compare/run.py');runner=importlib.util.module_from_spec(spec);spec.loader.exec_module(runner)
runner.BASELINE=BASE;runner.CANDIDATE=MAIN;runner.HARNESS='5dd2ad0b45f78f53758dc7a6a6e090e2b24dc79d'
original_selection=runner.selection
runner.selection=lambda: original_selection()+[f'BenchmarkProductionBatch/Repeated/{mode}/100' for mode in ['zero','storezero','slotzero','intersectzero']]+[f'BenchmarkRedundantProductionMiss/{mode}/Width{width}' for mode in ['activity','slot','mixed'] for width in [1,5,15,100]]
fixture=R/'lifecycle_probe_test.go';range_fixture=R/'redundant_production_miss_test.go'
extra_names=['lifecycle_probe_test.go','redundant_production_miss_test.go','boundary_audit_test.go','latency_probe_test.go','build_profile_test.go']
original_run=runner.public.run

def run(command,target,env):
 if command[:2]==['go','-C'] and '-c' in command:
  directory=Path(command[2])
  for name in extra_names:(directory/name).write_bytes((R/name).read_bytes())
  if directory.name=='candidate-src':
   for name in json.loads((R/'request.json').read_text())['patch_files']:(directory/name).write_bytes((R/'patch'/name).read_bytes())
 return original_run(command,target,env)
runner.public.run=run

def memory(pair,dump):
 directory=R/'memory';directory.mkdir();records=[]
 env=runner.environment(dump);runner.verify_prepared(pair)
 with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
  fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
  for scenario in ['cold','warm-rebuild','clean-rebuild']:
   for i,variant in enumerate(runner.ORDER):
    label=scenario+'-'+str(i)+'-'+variant;stage=directory/(label+'.stage');out=directory/(label+'.txt')
    runner.public.idle();started=time.time();samples=[]
    command=[str(pair/(variant+'.test')),'-test.run=^TestLifecycleMemorySnapshot$','-test.v','-test.count=1']
    child_env=dict(env,RULEIX_MEMORY_SCENARIO=scenario,RULEIX_MEMORY_STAGE=str(stage))
    with out.open('w') as stream:
     child=subprocess.Popen(command,stdout=stream,stderr=subprocess.STDOUT,env=child_env)
     while child.poll() is None:
      state=stage.read_text() if stage.exists() else ''
      if state in ['active','retained']:
       result=subprocess.run(['ps','-p',str(child.pid),'-o','rss='],capture_output=True,text=True)
       if result.returncode==0 and result.stdout.strip():samples.append({'unix':time.time(),'stage':state,'rss_bytes':int(result.stdout.strip())*1024})
      time.sleep(.005)
     assert child.returncode==0,out.read_text()
    payload=[line.split('LIFECYCLE_JSON=',1)[1] for line in out.read_text().splitlines() if 'LIFECYCLE_JSON=' in line];assert len(payload)==1,label
    measured=json.loads(payload[0]);active=[s for s in samples if s['stage']=='active'];retained=[s for s in samples if s['stage']=='retained'];assert active and retained,(label,samples)
    record={'label':label,'variant':variant,'scenario':scenario,'command':command,'seconds':time.time()-started,'measured':measured,'rss_peak_during_stage_bytes':max(s['rss_bytes'] for s in active),'rss_after_gc_bytes':retained[-1]['rss_bytes'],'rss_samples':samples}
    records.append(record);(directory/(label+'.json')).write_text(json.dumps(record,indent=2)+'\n');print('MEMORY',label,flush=True)
 (directory/'results.json').write_text(json.dumps(records,indent=2)+'\n')


from types import SimpleNamespace
phase=sys.argv[1];pair=R/'pair';dump=REPO/'.codex/data/production-dump.json'
patterns=['identical','rotate','unrelated','partial','alternating'];modes=['mixed','tiny','medium','broad','zero','storezero','slotzero','intersectzero',*patterns]
names=runner.selection()+[f'BenchmarkProductionBatch/Repeated/{m}/{w}' for m in patterns for w in [5,15,100]]+[f'BenchmarkAuditProductionBoundary/{m}/Width{w}' for m in modes for w in [16,32,64]]
assert len(names)==106
runner.selection=lambda:names
if phase=='prepare':
 pair.mkdir()
 with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
  fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB);runner.public.prepare(SimpleNamespace(output=pair,baseline=BASE,candidate=MAIN,harness=runner.HARNESS),runner.environment(dump))
 p=pair/'prepared.json';meta=json.loads(p.read_text())
 for name in extra_names:
  a=(pair/'baseline-src'/name).read_bytes();assert a==(pair/'candidate-src'/name).read_bytes();meta['fixture_sha256'][name]=hashlib.sha256(a).hexdigest()
 for v in ['baseline','candidate']:meta[v]['production_sha256']={p.name:hashlib.sha256(p.read_bytes()).hexdigest() for p in (pair/(v+'-src')).glob('*.go') if not p.name.endswith('_test.go')}
 meta['candidate_patch']=json.loads((R/'request.json').read_text())['patch_files'];meta['candidate_origin_is_not_unmodified_source']=True
 p.write_text(json.dumps(meta)+'\n')
elif phase=='search':
 runner.verify_prepared(pair);groups,_=runner.calibrate(pair,runner.environment(dump))
 for count,selected in groups.items():
  label='search-'+str(count);runner.measure(pair,dump,label,count,selected)
  d=pair/label;assert (d/'baseline-digest.json.boundary.json').read_bytes()==(d/'candidate-digest.json.boundary.json').read_bytes()
elif phase=='memory':memory(pair,dump)
elif phase=='latency':
 runner.verify_prepared(pair);d=R/'latency';d.mkdir();records=[];env=runner.environment(dump)
 with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
  fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
  for mode in ['cold','warm-rebuild','clean-rebuild']:
   for i,variant in enumerate(runner.ORDER):
    label=mode+'-'+str(i)+'-'+variant;cmd=[str(pair/(variant+'.test')),'-test.run=^TestLifecycleLatencySnapshot$','-test.v','-test.count=1']
    record=runner.public.run(cmd,d/(label+'.txt'),dict(env,RULEIX_LATENCY_SCENARIO=mode));payload=[l.split('LIFECYCLE_LATENCY_JSON=',1)[1] for l in (d/(label+'.txt')).read_text().splitlines() if 'LIFECYCLE_LATENCY_JSON=' in l];assert len(payload)==1
    records.append({'label':label,'variant':variant,'scenario':mode,'run':record,'measured':json.loads(payload[0])});(d/'results.json').write_text(json.dumps(records)+'\n');print('LATENCY',label,flush=True)
elif phase=='profile':
 env=runner.environment(dump);directory=R/'profiles';directory.mkdir();records=[]
 with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
  fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
  for mode in ['cold','clean-rebuild']:
   for variant in ['baseline','candidate']:
    d=directory/(mode+'-'+variant);d.mkdir();cmd=[str(pair/(variant+'.test')),'-test.run=^TestBuildHeapAudit$','-test.v','-test.count=1','-test.memprofilerate=1'];records.append(runner.public.run(cmd,d/'profile-run.txt',dict(env,RULEIX_HEAP_AUDIT_MODE=mode,RULEIX_HEAP_AUDIT_DIR=str(d))))
    for metric in ['alloc_space','inuse_space']:
     records.append(runner.public.run(['go','tool','pprof','-top','-nodecount=40','-nodefraction=0','-unit=bytes','-sample_index='+metric,'-base='+str(d/'before.mem'),'-focus=github.com/typomaker/ruleix.*buildIndex',str(pair/(variant+'.test')),str(d/'after.mem')],d/(metric+'-top.txt'),env))
 (directory/'commands.json').write_text(json.dumps(records)+'\n')
else:raise SystemExit(phase)
