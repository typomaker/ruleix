import os,subprocess
from pathlib import Path
r=Path(__file__).parent;env={**os.environ,'GOMAXPROCS':'1'}
for slots in [32,128]:
 for i,v in enumerate(['baseline','view','view','baseline','baseline','view']):
  binary='baseline-followup' if v=='baseline' else 'view'
  with (r/f'inactive-view-{slots}-{i}-{v}.txt').open('w') as f:subprocess.run([str(r/(binary+'.test')),'-test.run=^$','-test.bench=^BenchmarkOrderedSmall$/^CompareBy=true$/^Slots='+str(slots)+'$/^Search$','-test.benchtime=1s','-test.benchmem'],stdout=f,stderr=subprocess.STDOUT,env=env,check=True)
