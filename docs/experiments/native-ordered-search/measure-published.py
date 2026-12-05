"""Final production checkpoint: run only after every build/check has finished."""
import hashlib,json,os,subprocess
from pathlib import Path
r=Path(__file__).parent;env={**os.environ,'GOMAXPROCS':'1'}
binaries={'baseline':'baseline-followup','published':'published'}
meta={'baseline':'ca9231cc5db97bfa6d3a073ceaf57f3e5bc00836','candidate':json.loads((r/'published-metadata.json').read_text())['revision'],'gomaxprocs':1,'binaries':{v:hashlib.sha256((r/(n+'.test')).read_bytes()).hexdigest() for v,n in binaries.items()}}
(r/'published-measurement-metadata.json').write_text(json.dumps(meta,indent=2)+'\n')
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
for i,v in enumerate(['baseline','published','published','baseline','baseline','published']):
 for cohort,(pattern,duration) in patterns.items():run(v,f'published-{cohort}-{i}-{v}.txt',['-test.run=^$','-test.bench='+pattern,'-test.benchtime='+duration,'-test.benchmem'])
for i,v in enumerate(['baseline','published','published','baseline']):
 run(v,f'published-build-{i}-{v}.txt',['-test.run=^$','-test.bench=^BenchmarkOrderedSmall$/^CompareBy=(true|false)$/^Slots=(1|8)$/^(Build|Retained)$','-test.benchtime=5x','-test.benchmem'])
for v in ['baseline','published']:
 for kind,pattern,duration in [
  ('RangeBatch','^BenchmarkNativeConsumers$/^Range$/^Slots=1$/^Batch=100$/^Unique=false$','3s'),
  ('EQ','^BenchmarkOrderedSmall$/^CompareBy=true$/^Slots=8$/^Search$','2s'),
  ('Range','^BenchmarkOrderedSmall$/^CompareBy=false$/^Slots=8$/^Search$','2s'),
  ('All','^BenchmarkNativeConsumers$/^AllNative$/^Slots=8$/^Batch=100$/^Unique=false$','2s'),
  ('Build8','^BenchmarkOrderedSmall$/^CompareBy=true$/^Slots=8$/^Build$','1s')]:
  name=f'published-profile-{v}-{kind}'
  run(v,name+'.txt',['-test.run=^$','-test.bench='+pattern,'-test.benchtime='+duration,'-test.benchmem','-test.cpuprofile='+str(r/(name+'.cpu.pb.gz')),'-test.memprofile='+str(r/(name+'.mem.pb.gz'))])
 dest=r/('published-heap-'+v);dest.mkdir(exist_ok=True)
 run(v,f'published-heap-{v}.txt',['-test.run=^$','-test.bench=^BenchmarkOrderedSmall$/^CompareBy=(true|false)$/^Slots=8$/^Retained$','-test.benchtime=5x','-test.memprofilerate=1'],{'RULEIX_ORDERED_HEAP':str(dest)})
