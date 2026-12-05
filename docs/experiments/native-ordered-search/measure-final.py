"""Final production checkpoint: run only after every build/check has finished."""
import hashlib,json,os,subprocess
from pathlib import Path
r=Path(__file__).parent;env={**os.environ,'GOMAXPROCS':'1'}
binaries={'baseline':'baseline-followup','final':'final'}
meta={'baseline':'ca9231cc5db97bfa6d3a073ceaf57f3e5bc00836','candidate':json.loads((r/'verified-metadata.json').read_text())['revision'],'gomaxprocs':1,'binaries':{v:hashlib.sha256((r/(n+'.test')).read_bytes()).hexdigest() for v,n in binaries.items()}}
(r/'final-measurement-metadata.json').write_text(json.dumps(meta,indent=2)+'\n')
def run(v,name,args,extra=None):
 print(name,flush=True)
 with (r/name).open('w') as f:subprocess.run([str(r/(binaries[v]+'.test')),*args],stdout=f,stderr=subprocess.STDOUT,env={**env,**(extra or {})},check=True)
patterns={
 'matrix':('^BenchmarkNativeConsumers$','200ms'),
 'range':('^BenchmarkOrderedSmall$/^CompareBy=false$/^Slots=(1|8|32|128)$/^Search$','4096x'),
 'eq':('^BenchmarkOrderedSmall$/^CompareBy=true$/^Slots=(1|8|32|128)$/^Search$','1000000x'),
 'focus':('^BenchmarkNativeConsumers$/^(Range|RangeWildcard|CompareGTE)$/^Slots=1$/^Batch=100$/^Unique=false$','1s'),
 'production':('^BenchmarkOrderedSmallProduction$/^Search100$','1s'),
 'context':('^BenchmarkNativeContextRetained$','128x')}
for i,v in enumerate(['baseline','final','final','baseline','baseline','final']):
 for cohort,(pattern,duration) in patterns.items():run(v,f'final-{cohort}-{i}-{v}.txt',['-test.run=^$','-test.bench='+pattern,'-test.benchtime='+duration,'-test.benchmem'])

for i,v in enumerate(['baseline','final','final','baseline','baseline','final']):
 for name,pattern in [
  ('AllRange32','^BenchmarkNativeConsumers$/^AllRange$/^Slots=32$/^Batch=100$/^Unique=false$'),
  ('RangeWildcard32','^BenchmarkNativeConsumers$/^RangeWildcard$/^Slots=32$/^Batch=100$/^Unique=true$'),
  ('Shuffled8','^BenchmarkNativeConsumers$/^ShuffledRange$/^Slots=8$/^Batch=100$/^Unique=true$')]:
  run(v,f'final-fixed-{name}-{i}-{v}.txt',['-test.run=^$','-test.bench='+pattern,'-test.benchtime=128x','-test.benchmem'])
for v in ['baseline','final']:
 for shape in ['AllEQ','AllAlias']:
  name=f'final-hit-profile-{v}-{shape}'
  run(v,name+'.txt',['-test.run=^$','-test.bench=^BenchmarkNativeConsumers$/^'+shape+'$/^Slots=1$/^Batch=100$/^Unique=false$','-test.benchtime=3s','-test.benchmem','-test.cpuprofile='+str(r/(name+'.cpu.pb.gz')),'-test.memprofile='+str(r/(name+'.mem.pb.gz'))])
