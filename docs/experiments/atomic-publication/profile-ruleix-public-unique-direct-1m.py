import datetime,json,os,subprocess,time
from pathlib import Path
base=Path('/tmp/ruleix-atomic-trial');out=base/'profiles'/'public-unique-direct-1m';out.mkdir(parents=True,exist_ok=False)
env={k:v for k,v in os.environ.items()if not k.startswith('RULEIX_')};env.update(GOMAXPROCS='1',GOGC='100',RULEIX_RESOURCE_SIZE='1000000');env.pop('GOMEMLIMIT',None)
meta={'started_at':datetime.datetime.now(datetime.timezone.utc).isoformat(),'versions':{'flatunique':'0997375 plus identical benchmark overlay, manifest flatunique-source.json','directunique':'manifest directunique-source.json'},'orders':['flatunique','directunique','directunique','flatunique'],'env':{'GOMAXPROCS':'1','GOGC':'100','GOMEMLIMIT':None,'RULEIX_RESOURCE_SIZE':'1000000'},'benchtime':'2s','memprofilerate':16384,'cases':['uuid/1000000/hot','uuid/1000000/stride'],'note':'Diagnostic includes construction; focused Search reports exclude fixture stacks.'};(out/'metadata.json').write_text(json.dumps(meta,indent=2)+'\n')
jobs=[]
for case in meta['cases']:
 for n,version in enumerate(meta['orders']):
  folder=out/case.replace('/','-')/f'{n}-{version}';folder.mkdir(parents=True)
  pattern='^BenchmarkPublicUniqueSearch$/'+('/'.join('^'+part+'$'for part in case.split('/')))
  cmd=[str(base/(version+'.test')),'-test.run=^$','-test.bench='+pattern,'-test.benchtime=2s','-test.benchmem','-test.count=1','-test.cpuprofile='+str(folder/'cpu.pprof'),'-test.memprofile='+str(folder/'alloc.pprof'),'-test.memprofilerate=16384']
  print('Starting '+str(folder.relative_to(out)),flush=True)
  with (folder/'benchmark.txt').open('w')as log:
   p=subprocess.run(cmd,env=env,stdout=log,stderr=subprocess.STDOUT)
  if p.returncode:raise SystemExit(p.returncode)
  jobs.append({'case':case,'version':version,'folder':str(folder),'command':cmd});print('Finished '+str(folder.relative_to(out)),flush=True)
# Analysis begins only after every profiled process has exited.
for job in jobs:
 folder=Path(job['folder']);binary=str(base/(job['version']+'.test'))
 for name,flag in [('cpu','-top'),('alloc','-alloc_space')]:
  cmd=['go','tool','pprof','-top','-nodecount=35']+([]if name=='cpu'else[flag])+[binary,str(folder/(name+'.pprof'))]
  (folder/(name+'-top.txt')).write_text(subprocess.check_output(cmd,text=True))
for job in jobs:
 folder=Path(job['folder']);binary=str(base/(job['version']+'.test'))
 cmd=['go','tool','pprof','-top','-nodecount=40','-focus=searchBatch',binary,str(folder/'cpu.pprof')]
 (folder/'search-cpu-top.txt').write_text(subprocess.check_output(cmd,text=True))
(out/'jobs.json').write_text(json.dumps(jobs,indent=2)+'\n');print('Completed matched CPU/allocation profiles and top reports',flush=True)
