import subprocess,os
from pathlib import Path
r=Path(__file__).parent;env={**os.environ,'GOMAXPROCS':'1'}
for i,v in enumerate(['base-ranked','ranked','ranked','base-ranked','base-ranked','ranked']):
 print(i,v,flush=True)
 with (r/f'final-matrix-{i}-{v}.txt').open('w') as f:subprocess.run([str(r/(v+'.test')),'-test.run=^$','-test.bench=^BenchmarkNativeConsumers$','-test.benchtime=100ms','-test.benchmem'],stdout=f,stderr=subprocess.STDOUT,env=env,check=True)
for i,v in enumerate(['base-ranked','ranked','ranked','base-ranked']):
 with (r/f'context-{i}-{v}.txt').open('w') as f:subprocess.run([str(r/(v+'.test')),'-test.run=^$','-test.bench=^BenchmarkNativeContextRetained$','-test.benchtime=128x','-test.benchmem'],stdout=f,stderr=subprocess.STDOUT,env=env,check=True)
