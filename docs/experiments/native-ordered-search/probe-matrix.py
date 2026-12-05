import subprocess,os
from pathlib import Path
r=Path(__file__).parent;env={**os.environ,'GOMAXPROCS':'1'}
for i,v in enumerate(['before-matrix','shared','shared','before-matrix','before-matrix','shared']):
 print(i,v,flush=True)
 with (r/f'matrix-{i}-{v}.txt').open('w') as f:subprocess.run([str(r/(v+'.test')),'-test.run=^$','-test.bench=^BenchmarkNativeConsumers$/(EQ|AllEQ|AllNative|AllAlias|AllRange|Mixed|Wildcard|ShuffledRange)/Slots=(1|8|32)/Batch=(1|100)/Unique=(true|false)$','-test.benchtime=100ms','-test.benchmem'],stdout=f,stderr=subprocess.STDOUT,env=env,check=True)
