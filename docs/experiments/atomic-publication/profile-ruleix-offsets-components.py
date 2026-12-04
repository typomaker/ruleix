import datetime,hashlib,json,os,subprocess
from pathlib import Path
base=Path('/tmp/ruleix-atomic-trial');out=base/'profiles'/'offsets-checkpoint';binary=base/'checkpoint.test'
out.mkdir(parents=True,exist_ok=False)
env={k:v for k,v in os.environ.items()if not k.startswith('RULEIX_')};env.update(GOMAXPROCS='4',GOGC='100');env.pop('GOMEMLIMIT',None)
meta={'revision':'88990cd75c3fc0f39869c62793926209a95af29c','binary_sha256':hashlib.sha256(binary.read_bytes()).hexdigest(),'source_manifest':str(base/'checkpoint-source.json'),'started_at':datetime.datetime.now(datetime.timezone.utc).isoformat(),'orders':['native','paged','paged','native'],'env':{'GOMAXPROCS':'4','GOGC':'100','GOMEMLIMIT':None},'benchtime':'2s','memprofilerate':16384,'cases':['uint64/hot','uint64/stride','uuid/hot','uuid/stride'],'note':'Component diagnostic; profile includes construction. Normal timing controls remain separate.'}
(out/'metadata.json').write_text(json.dumps(meta,indent=2)+'\n');jobs=[]
for case in meta['cases']:
 for n,version in enumerate(meta['orders']):
  folder=out/case.replace('/','-')/f'{n}-{version}';folder.mkdir(parents=True)
  pattern='^BenchmarkPersistentOffsetsLookup$/'+('/'.join('^'+part+'$'for part in (case+'/'+version).split('/')))
  cmd=[str(binary),'-test.run=^$','-test.bench='+pattern,'-test.benchtime=2s','-test.benchmem','-test.count=1','-test.cpuprofile='+str(folder/'cpu.pprof'),'-test.memprofile='+str(folder/'alloc.pprof'),'-test.memprofilerate=16384']
  print('Starting '+str(folder.relative_to(out)),flush=True)
  with (folder/'benchmark.txt').open('w')as log:p=subprocess.run(cmd,env=env,stdout=log,stderr=subprocess.STDOUT)
  if p.returncode:raise SystemExit(p.returncode)
  jobs.append({'case':case,'version':version,'folder':str(folder),'command':cmd});print('Finished '+str(folder.relative_to(out)),flush=True)
for job in jobs:
 folder=Path(job['folder'])
 for name in ['cpu','alloc']:
  cmd=['go','tool','pprof','-top','-nodecount=40']+([]if name=='cpu'else['-alloc_space'])+[str(binary),str(folder/(name+'.pprof'))]
  (folder/(name+'-top.txt')).write_text(subprocess.check_output(cmd,text=True))
(out/'jobs.json').write_text(json.dumps(jobs,indent=2)+'\n');print('Completed all component profiles and reports',flush=True)
