import os,subprocess
from pathlib import Path
r=Path(__file__).parent;env={**os.environ,'GOMAXPROCS':'1'}
for v in ['baseline','accepted','compact']:
 binary='baseline-followup' if v=='baseline' else v
 for kind,pattern,cycles in [('RangeBatch','^BenchmarkNativeConsumers$/Range$/Slots=1$/Batch=100$/Unique=false$','3s'),('Context7','^BenchmarkNativeContextRetained$/Distinct=7$','128x'),('Build8','^BenchmarkOrderedSmall$/CompareBy=true/Slots=8/Build$','1s')]:
  name=f'followup-pre-{v}-{kind}'
  args=['-test.run=^$','-test.bench='+pattern,'-test.benchtime='+cycles,'-test.benchmem','-test.cpuprofile='+str(r/(name+'.cpu.pb.gz')),'-test.memprofile='+str(r/(name+'.mem.pb.gz'))]
  if kind=='Context7':args.append('-test.memprofilerate=1')
  print(name,flush=True)
  with (r/(name+'.txt')).open('w') as f:subprocess.run([str(r/(binary+'.test')),*args],stdout=f,stderr=subprocess.STDOUT,env=env,check=True)
