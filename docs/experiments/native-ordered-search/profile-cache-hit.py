import os,subprocess
from pathlib import Path
r=Path(__file__).parent;env={**os.environ,'GOMAXPROCS':'1'}
for v in ['baseline-followup','accepted','published']:
 for shape in ['AllEQ','AllAlias']:
  name=f'cache-hit-{v}-{shape}'
  args=['-test.run=^$','-test.bench=^BenchmarkNativeConsumers$/^'+shape+'$/^Slots=1$/^Batch=100$/^Unique=false$','-test.benchtime=3s','-test.benchmem','-test.cpuprofile='+str(r/(name+'.cpu.pb.gz')),'-test.memprofile='+str(r/(name+'.mem.pb.gz'))]
  print(name,flush=True)
  with (r/(name+'.txt')).open('w') as f:subprocess.run([str(r/(v+'.test')),*args],stdout=f,stderr=subprocess.STDOUT,env=env,check=True)
