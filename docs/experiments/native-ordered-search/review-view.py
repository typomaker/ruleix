"""Reproduce screen signals with interleaving inside each cohort."""
import json,os,subprocess
from pathlib import Path
r=Path(__file__).parent;env={**os.environ,'GOMAXPROCS':'1'}
names=sorted({x['name'] for x in json.loads((r/'view-gate.json').read_text())})
for j,name in enumerate(names):
 pattern='/'.join('^'+p+'$' for p in name.split('/'))
 for i,v in enumerate(['baseline','view','view','baseline','baseline','view']):
  print(j,i,v,name,flush=True)
  binary='baseline-followup' if v=='baseline' else 'view'
  with (r/f'review-view-{j}-{i}-{v}.txt').open('w') as f:subprocess.run([str(r/(binary+'.test')),'-test.run=^$','-test.bench='+pattern,'-test.benchtime=1s','-test.benchmem'],stdout=f,stderr=subprocess.STDOUT,env=env,check=True)
for v in ['baseline','view']:
 binary='baseline-followup' if v=='baseline' else 'view'
 for batch in [1,100]:
  name=f'review-wide-{v}-{batch}'
  with (r/(name+'.txt')).open('w') as f:subprocess.run([str(r/(binary+'.test')),'-test.run=^$','-test.bench=^BenchmarkNativeConsumers$/^WideAllEQ$/^Slots=1$/^Batch='+str(batch)+'$/^Unique=true$','-test.benchtime=3s','-test.cpuprofile='+str(r/(name+'.cpu.pb.gz')),'-test.memprofile='+str(r/(name+'.mem.pb.gz'))],stdout=f,stderr=subprocess.STDOUT,env=env,check=True)
