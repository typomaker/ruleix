import os,subprocess,json,time
from pathlib import Path
base=Path('/tmp/ruleix-atomic-trial');d=base/'results/final-uuid-stride-repeat';d.mkdir(exist_ok=False)
env={k:v for k,v in os.environ.items()if not k.startswith('RULEIX_')};env.update(GOMAXPROCS='1',GOGC='100',RULEIX_RESOURCE_SIZE='5000000');env.pop('GOMEMLIMIT',None)
orders=[['flatunique','finaltrial'],['finaltrial','flatunique'],['flatunique','finaltrial']]
args=['-test.run=^$','-test.bench=^BenchmarkPublicUniqueSearch$/^uuid$/^5000000$/^stride$','-test.benchtime=2s','-test.benchmem']
(d/'metadata.json').write_text(json.dumps({'orders':orders,'args':args,'env':{'GOMAXPROCS':'1','GOGC':'100','RULEIX_RESOURCE_SIZE':'5000000'},'reason':'Repeat the small +0.1% median UUID-stride signal from two initial pairs before classifying it; identical frozen binaries.'},indent=2))
for i,order in enumerate(orders):
 for v in order:
  stem=f'{i}-{v}';print('Starting '+stem,flush=True)
  r=subprocess.run([str(base/(v+'.test'))]+args,env=env,capture_output=True,text=True);(d/(stem+'.txt')).write_text(r.stdout+r.stderr);assert r.returncode==0
  print(r.stdout,flush=True)
print('Completed repeat',flush=True)
