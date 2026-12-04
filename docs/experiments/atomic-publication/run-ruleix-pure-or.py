import subprocess,os,json
from pathlib import Path
base=Path('/tmp/ruleix-atomic-trial');d=base/'results/pure-or-control';d.mkdir(exist_ok=False)
env=dict(os.environ,GOMAXPROCS='1',GOGC='100');env.pop('GOMEMLIMIT',None)
for i,order in enumerate([['flat','flatids'],['flatids','flat'],['flat','flatids']]):
 for v in order:
  print(i,v,flush=True);r=subprocess.run([str(base/(v+'.test')),'-test.run=^$','-test.bench=^BenchmarkBitmapOrStrategies$','-test.benchtime=500ms','-test.benchmem'],env=env,capture_output=True,text=True);(d/f'{i}-{v}.txt').write_text(r.stdout+r.stderr);assert r.returncode==0
print('Done',flush=True)
