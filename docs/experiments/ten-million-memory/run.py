# Latest local result: 10M rows, GOMAXPROCS=1 GOGC=100, three runs/mode.
# Index 275.00/277.77 MB cold/rebuilt; observed heap increment peaks <=582.55 MB.
# Reproduction wrapper: same measured fixtures; only output/bootstrap paths changed.
import fcntl,hashlib,importlib.util,io,json,os,platform,subprocess,tarfile,time
from pathlib import Path
P=Path(__file__).resolve().parents[3];R=Path(os.environ.get('RULEIX_SCALE_OUTPUT',str(P/'.tmp/ten-million-memory-reproduce'))).resolve();R.mkdir(parents=True,exist_ok=False);
for name in ['scale_model_test.go','scale_memory_test.go']:(R/name).write_bytes((Path(__file__).parent/(name+'.txt')).read_bytes())
(R/'request.json').write_bytes((Path(__file__).parent/'evidence/request.json').read_bytes());
spec=importlib.util.spec_from_file_location('public',P/'docs/experiments/public-production/run.py');public=importlib.util.module_from_spec(spec);spec.loader.exec_module(public)
def digest(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def save(p,data):p.write_text(json.dumps(data)+'\n')
env=dict(os.environ,GOMAXPROCS='1',GOGC='100',GOMEMLIMIT='off',RULEIX_PRODUCTION_DUMP=str(P/'.codex/data/production-dump.json'))
assert digest(Path(env['RULEIX_PRODUCTION_DUMP']))==public.EXPECTED_DUMP
request=json.loads((R/'request.json').read_text());source=R/'snapshot';source.mkdir(exist_ok=True);revision=request['baseline'];names=public.git('ls-tree','--name-only',revision).decode().splitlines();production=[n for n in names if n.endswith('.go') and not n.endswith('_test.go')]
with tarfile.open(fileobj=io.BytesIO(public.git('archive',revision,*production,'go.mod','go.sum'))) as bundle:bundle.extractall(source,filter='data')
for n in public.FIXTURES:(source/n).write_bytes(public.git('show',revision+':'+n))
(source/'heap_probe_test.go').write_text('package ruleix_test\nimport "runtime"\nfunc heapAlloc() uint64 {var m runtime.MemStats;runtime.ReadMemStats(&m);return m.HeapAlloc}\n')
for n in ['scale_model_test.go','scale_memory_test.go']:(source/n).write_bytes((R/n).read_bytes())
metadata={'revision':revision,'release':request['release'],'production_sha256':{n:digest(source/n) for n in production},'fixture_sha256':{p.name:digest(p) for p in source.glob('*_test.go')},'dump_sha256':public.EXPECTED_DUMP,'platform':platform.platform(),'GOMAXPROCS':1,'GOGC':100,'GOMEMLIMIT':'off','rows':10000000,'scenario':'namespaced production cohorts; no unique-ID alternative'}
records=[];results=[]
while True:
 try:public.idle();break
 except RuntimeError as error:
  save(R/'state.json',{'phase':'waiting-for-exclusive-host','reason':str(error)});time.sleep(5)
with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
 fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB);public.idle();metadata['go']=subprocess.check_output(['go','version'],text=True).strip()
 binary=R/'scale.test';records.append(public.run(['go','-C',str(source),'test','-c','-o',str(binary)],R/'build.txt',env));metadata['binary_sha256']=digest(binary);save(R/'prepared.json',metadata)
 records.append(public.run([str(binary),'-test.run=^TestScaleModelSmall$','-test.v'],R/'small-tests.txt',env));print('Small model and scalar checks passed',flush=True)
 for i,mode in enumerate(['cold','clean-rebuild','cold','clean-rebuild','cold','clean-rebuild']):
  assert digest(binary)==metadata['binary_sha256'];public.idle();label=str(i)+'-'+mode;directory=R/label;directory.mkdir();stage=directory/'stage';output=directory/'run.txt';samples=[];cmd=[str(binary),'-test.run=^TestScaleTenMillionMemory$','-test.v','-test.count=1','-test.timeout=20m'];started=time.time()
  save(R/'state.json',{'phase':'measuring','label':label,'started':started});print('START',label,flush=True)
  with output.open('w') as stream:
   child=subprocess.Popen(cmd,stdout=stream,stderr=subprocess.STDOUT,env=dict(env,RULEIX_SCALE_MODE=mode,RULEIX_SCALE_STAGE=str(stage)))
   while child.poll() is None:
    state=stage.read_text() if stage.exists() else ''
    if state in ['active','retained-with-builder','retained-index']:
     ps=subprocess.run(['ps','-p',str(child.pid),'-o','rss=,stat='],capture_output=True,text=True);fields=ps.stdout.split()
     if ps.returncode==0 and len(fields)>=2 and int(fields[0])>0 and not fields[1].startswith('Z'):samples.append({'unix':time.time(),'stage':state,'rss_bytes':int(fields[0])*1024,'process_status':fields[1]})
    time.sleep(.02)
   assert child.returncode==0,output.read_text()
  public.idle();payload=[l.split('SCALE_MEMORY_JSON=',1)[1] for l in output.read_text().splitlines() if 'SCALE_MEMORY_JSON=' in l];assert len(payload)==1,label;measured=json.loads(payload[0]);active=[s['rss_bytes'] for s in samples if s['stage']=='active'];retained=[s['rss_bytes'] for s in samples if s['stage']=='retained-index'];assert active and retained,label
  result={'label':label,'command':cmd,'seconds':time.time()-started,'measured':measured,'observed_active_peak_rss_bytes':max(active),'last_positive_index_stage_rss_bytes':retained[-1],'rss_samples':samples};save(directory/'result.json',result);results.append(result);save(R/'results.json',results);print('DONE',label,'retained index MB',round(measured['post_gc_index_above_fixture_bytes']/1e6,2),'peak increment MB',round(measured['peak_heap_above_fixture_bytes']/1e6,2),flush=True)
 save(R/'commands.json',records)
save(R/'state.json',{'phase':'complete','runs':len(results)});print('All six10M measurements and public scalar checks passed',flush=True)
