import subprocess,os
from pathlib import Path
r=Path(__file__).parent;env={**os.environ,'GOMAXPROCS':'1'}
for i,v in enumerate(['before','value','value','before','before','value']):
 print(i,v,flush=True)
 with (r/f'value-{i}-{v}.txt').open('w') as f:subprocess.run([str(r/(v+'.test')),'-test.run=^$','-test.bench=^BenchmarkOrderedSmall$/CompareBy=(true|false)/Slots=(1|8|32|128)/Search$','-test.benchtime=300ms','-test.benchmem'],stdout=f,stderr=subprocess.STDOUT,env=env,check=True)
for v in ['before','value']:
 dest=r/('heap-'+v);dest.mkdir(exist_ok=True)
 with (r/f'value-retained-{v}.txt').open('w') as f:subprocess.run([str(r/(v+'.test')),'-test.run=^$','-test.bench=^BenchmarkOrderedSmall$/CompareBy=(true|false)/Slots=8/Retained$','-test.benchtime=5x','-test.benchmem','-test.memprofilerate=1'],stdout=f,stderr=subprocess.STDOUT,env={**env,'RULEIX_ORDERED_HEAP':str(dest)},check=True)
