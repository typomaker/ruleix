import os,subprocess,json,hashlib
from pathlib import Path
r=Path(__file__).parent;env={**os.environ,'GOMAXPROCS':'1'}
meta={'baseline':'ca9231cc5db97bfa6d3a073ceaf57f3e5bc00836','go':subprocess.check_output(['go','version'],text=True).strip(),'gomaxprocs':1,'binaries':{}}
for v in ['baseline','accepted']:meta['binaries'][v]=hashlib.sha256((r/(v+'.test')).read_bytes()).hexdigest()
(r/'measurement-metadata.json').write_text(json.dumps(meta,indent=2)+'\n')
def run(v,name,args,extra=None):
 print(name,flush=True)
 with (r/name).open('w') as f:subprocess.run([str(r/(v+'.test')),*args],stdout=f,stderr=subprocess.STDOUT,env={**env,**(extra or {})},check=True)
for i,v in enumerate(['baseline','accepted','accepted','baseline','baseline','accepted']):
 run(v,f'accept-matrix-{i}-{v}.txt',['-test.run=^$','-test.bench=^BenchmarkNativeConsumers$','-test.benchtime=200ms','-test.benchmem'])
import statistics
matrix={}
for path in r.glob('accept-matrix-*.txt'):
 variant='baseline' if 'baseline' in path.name else 'accepted'
 for line in path.read_text().splitlines():
  if line.startswith('Benchmark'):
   fields=line.split();matrix.setdefault(fields[0],{}).setdefault(variant,[]).append([float(fields[2]),float(fields[4]),float(fields[6])])
adverse=[]
for name,variants in matrix.items():
 old=[statistics.median(v[k] for v in variants['baseline']) for k in range(3)]
 new=[statistics.median(v[k] for v in variants['accepted']) for k in range(3)]
 if new[0]>old[0]*1.08 or new[1]>old[1]*1.02+32 or new[2]>old[2]+2:adverse.append((name,old,new))
(r/'accept-matrix-gate.json').write_text(json.dumps(adverse,indent=2)+'\n')
if adverse:
 print('Matrix requires investigation:',adverse,flush=True)
 raise SystemExit(2)
for i,v in enumerate(['baseline','accepted','accepted','baseline','baseline','accepted']):
 # Use fixed, identical full query cycles for range bytes/allocation comparison.
 run(v,f'accept-range-{i}-{v}.txt',['-test.run=^$','-test.bench=^BenchmarkOrderedSmall$/CompareBy=false/Slots=(1|8|32|128)/Search$','-test.benchtime=4096x','-test.benchmem'])
 run(v,f'accept-eq-{i}-{v}.txt',['-test.run=^$','-test.bench=^BenchmarkOrderedSmall$/CompareBy=true/Slots=(1|8|32|128)/Search$','-test.benchtime=1000000x','-test.benchmem'])
 run(v,f'accept-production-{i}-{v}.txt',['-test.run=^$','-test.bench=^BenchmarkOrderedSmallProduction$/Search100$','-test.benchtime=1s','-test.benchmem'])
for i,v in enumerate(['baseline','accepted','accepted','baseline']):
 run(v,f'accept-context-{i}-{v}.txt',['-test.run=^$','-test.bench=^BenchmarkNativeContextRetained$','-test.benchtime=128x','-test.benchmem'])
 run(v,f'accept-build-{i}-{v}.txt',['-test.run=^$','-test.bench=^BenchmarkOrderedSmall$/CompareBy=(true|false)/Slots=(1|8)/(Build|Retained)$','-test.benchtime=5x','-test.benchmem'])
for v in ['baseline','accepted']:
 dest=r/('accepted-heap-'+v);dest.mkdir(exist_ok=True)
 for kind,pattern in [('EQ','^BenchmarkOrderedSmall$/CompareBy=true/Slots=8/Search$'),('Range','^BenchmarkOrderedSmall$/CompareBy=false/Slots=8/Search$'),('All','^BenchmarkNativeConsumers$/AllEQ$/Slots=8$/Batch=100$/Unique=false$')]:
  run(v,f'accept-cpu-{v}-{kind}.txt',['-test.run=^$','-test.bench='+pattern,'-test.benchtime=2s','-test.cpuprofile='+str(r/f'accept-{v}-{kind}.cpu.pb.gz'),'-test.memprofile='+str(r/f'accept-{v}-{kind}.mem.pb.gz')])
 run(v,f'accept-heap-{v}.txt',['-test.run=^$','-test.bench=^BenchmarkOrderedSmall$/CompareBy=(true|false)/Slots=8/Retained$','-test.benchtime=5x','-test.memprofilerate=1'],{'RULEIX_ORDERED_HEAP':str(dest)})
 run(v,f'accept-production-build-{v}.txt',['-test.run=^$','-test.bench=^BenchmarkOrderedSmallProduction$/(Build|Retained)$','-test.benchtime=3x','-test.cpuprofile='+str(r/f'accept-{v}-Build.cpu.pb.gz'),'-test.memprofile='+str(r/f'accept-{v}-Build.mem.pb.gz')],{'RULEIX_ORDERED_HEAP':str(dest)})
for i,v in enumerate(['baseline','accepted','accepted','baseline']):
 run(v,f'accept-production-5m-{i}-{v}.txt',['-test.run=^$','-test.bench=^BenchmarkOrderedSmallProduction$/(Build|Retained)$','-test.benchtime=1x','-test.benchmem'],{'RULEIX_ORDERED_ENTRIES':'5000000'})
 run(v,f'accept-native-5m-{i}-{v}.txt',['-test.run=^$','-test.bench=^BenchmarkNativeLarge$/(Build|Retained)$','-test.benchtime=1x','-test.benchmem'],{'RULEIX_NATIVE_ENTRIES':'5000000'})
for i,v in enumerate(['baseline','accepted','accepted','baseline']):
 run(v,f'accept-native-search-5m-{i}-{v}.txt',['-test.run=^$','-test.bench=^BenchmarkNativeLarge$/Search$','-test.benchtime=1000000x','-test.benchmem'],{'RULEIX_NATIVE_ENTRIES':'5000000'})
