import os,subprocess
from pathlib import Path
r=Path(__file__).parent;env={**os.environ,'GOMAXPROCS':'1'}
patterns={
 'focused-range':'^BenchmarkNativeConsumers$/(Range|RangeWildcard|CompareGTE)$/Slots=1$/Batch=100$/Unique=false$',
 'focused-inactive':'^BenchmarkNativeConsumers$/AllNative$/Slots=(1|32)$/Batch=1$/Unique=true$',
 'inactive':'^BenchmarkOrderedSmall$/CompareBy=true/Slots=128/Search$',
 'context':'^BenchmarkNativeContextRetained$',
 'production':'^BenchmarkOrderedSmallProduction$/Search100$'}
for i,v in enumerate(['baseline','compact','compact','baseline','baseline','compact']):
 for name,pattern in patterns.items():
  print(name,i,v,flush=True)
  args=['-test.run=^$','-test.bench='+pattern,'-test.benchtime='+('128x' if name=='context' else '1s'),'-test.benchmem']
  with (r/f'followup-{name}-{i}-{v}.txt').open('w') as f:subprocess.run([str(r/(('baseline-followup' if v=='baseline' else v)+'.test')),*args],stdout=f,stderr=subprocess.STDOUT,env=env,check=True)
for v in ['baseline','compact']:
 for shape in ['Range','RangeWildcard']:
  name=f'followup-profile-{v}-{shape}'
  args=['-test.run=^$','-test.bench=^BenchmarkNativeConsumers$/'+shape+'$/Slots=1$/Batch=100$/Unique=false$','-test.benchtime=3s','-test.cpuprofile='+str(r/(name+'.cpu.pb.gz')),'-test.memprofile='+str(r/(name+'.mem.pb.gz'))]
  with (r/(name+'.txt')).open('w') as f:subprocess.run([str(r/(('baseline-followup' if v=='baseline' else v)+'.test')),*args],stdout=f,stderr=subprocess.STDOUT,env=env,check=True)
