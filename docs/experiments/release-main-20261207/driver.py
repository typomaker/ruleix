import fcntl,hashlib,importlib.util,json,os,subprocess,sys,time
from pathlib import Path
R=Path(os.environ.get('RULEIX_COMPARISON_DIR','/private/tmp/ruleix-release-main-20261207'));REPO=Path(os.environ.get('RULEIX_COMPARISON_REPO','/Users/albertsultanov/Project/ruleix'));BASE='a859f9d15e8ff98575d0e7ae4bb2c77fb46491c4';MAIN='f6e355f4427d22470cfe5f19795c2fda8767be2b'
spec=importlib.util.spec_from_file_location('release_compare',REPO/'docs/experiments/release-v0101-compare/run.py');runner=importlib.util.module_from_spec(spec);spec.loader.exec_module(runner)
runner.BASELINE=BASE;runner.CANDIDATE=MAIN;runner.HARNESS=MAIN
original_selection=runner.selection
runner.selection=lambda: original_selection()+[f'BenchmarkProductionBatch/Repeated/{mode}/100' for mode in ['zero','storezero','slotzero','intersectzero']]+[f'BenchmarkRedundantProductionMiss/{mode}/Width{width}' for mode in ['activity','slot','mixed'] for width in [1,5,15,100]]
fixture=R/'lifecycle_probe_test.go';range_fixture=R/'redundant_production_miss_test.go'
original_run=runner.public.run

def run(command,target,env):
 if command[:2]==['go','-C'] and '-c' in command:
  directory=Path(command[2]);(directory/fixture.name).write_bytes(fixture.read_bytes());(directory/range_fixture.name).write_bytes(range_fixture.read_bytes())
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

phase=sys.argv[1];pair=R/'pair';dump=REPO/'.codex/data/production-dump.json'
if phase=='prepare':
 subprocess.run(['gofmt','-w',str(fixture)],check=True)
 range_fixture.write_bytes(subprocess.check_output(['git','show','4defde49492a3b7c883250edbe5a1fe09561b6a2:redundant_production_miss_test.go'],cwd=REPO))
 from types import SimpleNamespace
 pair.mkdir()
 with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
  fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
  runner.public.prepare(SimpleNamespace(output=pair,baseline=BASE,candidate=MAIN,harness=MAIN),runner.environment(dump))
 p=pair/'prepared.json';meta=json.loads(p.read_text())
 for name in [fixture.name,range_fixture.name]:
  data=(pair/'baseline-src'/name).read_bytes();assert data==(pair/'candidate-src'/name).read_bytes();meta['fixture_sha256'][name]=hashlib.sha256(data).hexdigest()
 meta['additional_fixture_notes']={'lifecycle_probe':'Separate memory-only test; does not execute in Search timing or production oracle runs.','range_misses_source':'4defde49 test fixture only, identical on both production revisions.'}
 p.write_text(json.dumps(meta,indent=2)+'\n')
elif phase=='search':
 env=runner.environment(dump);runner.verify_prepared(pair);groups,_=runner.calibrate(pair,env)
 assert sum(map(len,groups.values()))==52
 for count,names in groups.items():runner.measure(pair,dump,'search-'+str(count),count,names)
elif phase=='confirm':
 names=[f'BenchmarkProductionBatch/Repeated/{mode}/{width}' for mode,width in [('slotzero',1),('slotzero',5),('storezero',1),('storezero',5),('storezero',100),('zero',1),('zero',5),('zero',15)]]
 runner.verify_prepared(pair);runner.measure(pair,dump,'confirm-no-match',500000,names)
elif phase=='memory':memory(pair,dump)
else:raise SystemExit('Unknown phase')
