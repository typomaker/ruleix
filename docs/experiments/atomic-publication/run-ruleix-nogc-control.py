import os,subprocess,json,time
from pathlib import Path
p=Path('/tmp/ruleix-atomic-trial/results/nogc-batch');p.mkdir(exist_ok=False)
env=dict(os.environ,GOMAXPROCS='1',GOGC='off');env.pop('GOMEMLIMIT',None)
cmdargs=['-test.run=^$','-test.bench=^BenchmarkSyncPublicSearch$/^(composite|lossy)$/^(16|100)$','-test.benchtime=1s','-test.benchmem']
(p/'metadata.json').write_text(json.dumps({'diagnostic':'bounded GC-disabled control; not production configuration','env':{'GOGC':'off','GOMAXPROCS':'1'},'args':cmdargs,'orders':[['flat','flatids'],['flatids','flat'],['flat','flatids']]},indent=2))
for i,order in enumerate([['flat','flatids'],['flatids','flat'],['flat','flatids']]):
 for version in order:
  name=f'{i}-{version}';print(name,flush=True)
  r=subprocess.run(['/tmp/ruleix-atomic-trial/'+version+'.test']+cmdargs,env=env,capture_output=True,text=True)
  (p/(name+'.txt')).write_text(r.stdout+r.stderr);assert r.returncode==0
  print(r.stdout,flush=True)
