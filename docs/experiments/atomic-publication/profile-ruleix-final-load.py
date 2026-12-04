import os,subprocess,json,time
from pathlib import Path
base=Path('/tmp/ruleix-atomic-trial');d=base/'results/final-load-profiles';d.mkdir(exist_ok=False)
env={k:v for k,v in os.environ.items()if not k.startswith('RULEIX_')};env.update(GOMAXPROCS='4',GOGC='100',RULEIX_RESOURCE_SIZE='5000000');env.pop('GOMEMLIMIT',None)
order=['flat','finaltrial','finaltrial','flat'];args=['-test.run=^$','-test.bench=^BenchmarkResourceAttachedIndex$/^5000000$/^regular$','-test.benchtime=1x','-test.benchmem','-test.memprofilerate=524288']
(d/'metadata.json').write_text(json.dumps({'order':order,'args':args,'env':{'GOMAXPROCS':'4','GOGC':'100','RULEIX_RESOURCE_SIZE':'5000000'},'source_manifests':['flat-sources.json','finaltrial-sources.json'],'note':'CPU and allocation profiles of complete initial load control, not empty Build alone. Phase-specific attribution uses call stacks; forced GCs and fixture generation may appear.'},indent=2))
for i,v in enumerate(order):
 p=d/f'{i}-{v}';cmd=[str(base/(v+'.test'))]+args+['-test.cpuprofile='+str(p)+'.cpu','-test.memprofile='+str(p)+'.mem'];print('Starting '+p.name,flush=True)
 with p.with_suffix('.txt').open('w')as f:subprocess.run(cmd,env=env,stdout=f,stderr=subprocess.STDOUT,check=True)
 print('Finished '+p.name,flush=True)
for i,v in enumerate(order):
 p=d/f'{i}-{v}'
 for ext,extra in [('cpu',[]),('mem',['-alloc_space'])]:
  for focus,pattern in [('all',None),('load','ruleix.*(Upsert|Build|Sync)')]:
   cmd=['go','tool','pprof','-top','-nodecount=50']+extra+(['-focus='+pattern]if pattern else[])+[str(base/(v+'.test')),str(p)+'.'+ext]
   r=subprocess.run(cmd,capture_output=True,text=True);(d/f'{i}-{v}-{ext}-{focus}.txt').write_text(r.stdout+r.stderr)
print('Completed matched load profiles',flush=True)
