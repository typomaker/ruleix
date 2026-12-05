import subprocess,os
from pathlib import Path
r=Path(__file__).parent;env={**os.environ,'GOMAXPROCS':'1'}
for i,v in enumerate(['before-matrix','cache','cache','before-matrix','before-matrix','cache']):
 print(i,v,flush=True)
 with (r/f'cache-matrix-{i}-{v}.txt').open('w') as f:subprocess.run([str(r/(v+'.test')),'-test.run=^$','-test.bench=^BenchmarkNativeConsumers$/(EQ|AllEQ|AllNative|AllAlias|AllRange|Mixed|Wildcard|ShuffledRange)/Slots=(1|8|32)/Batch=(1|100)/Unique=(true|false)$','-test.benchtime=100ms','-test.benchmem'],stdout=f,stderr=subprocess.STDOUT,env=env,check=True)
for v in ['before-matrix','cache']:
 for shape in ['AllEQ','AllRange','Mixed','Wildcard']:
  with (r/f'cache-profile-{v}-{shape}.txt').open('w') as f:subprocess.run([str(r/(v+'.test')),'-test.run=^$','-test.bench=^BenchmarkNativeConsumers$/'+shape+'/Slots=8/Batch=100/Unique=false$','-test.benchtime=1s','-test.cpuprofile='+str(r/f'cache-{v}-{shape}.cpu.pb.gz'),'-test.memprofile='+str(r/f'cache-{v}-{shape}.mem.pb.gz')],stdout=f,stderr=subprocess.STDOUT,env=env,check=True)
