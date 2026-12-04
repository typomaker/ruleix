import subprocess,os,json,hashlib
from pathlib import Path
r=Path(__file__).parent;env={**os.environ,'GOMAXPROCS':'1'}
m=json.loads((r/'metadata.json').read_text())
for v,bin in [('before','before-heap'),('bulk','bulk-heap')]:
 m['variants'][v]['heap_binary_sha256']=hashlib.sha256((r/(bin+'.test')).read_bytes()).hexdigest()
(r/'metadata.json').write_text(json.dumps(m,indent=2)+'\n')
def run(v,name,args,extra=None):
 print(name,flush=True)
 binary={'before':'before-heap','bulk':'bulk-heap','first':'first'}[v]
 with (r/name).open('w') as f:subprocess.run([str(r/(binary+'.test')),*args],stdout=f,stderr=subprocess.STDOUT,env={**env,**(extra or {})},check=True)
for i,v in enumerate(['before','bulk','bulk','before','before','bulk']):
 run(v,f'bulk-search-{i}-{v}.txt',['-test.run=^$','-test.bench=^BenchmarkOrderedSmall$/CompareBy=(true|false)/Slots=(1|8|32|128)/Search$','-test.benchtime=300ms','-test.benchmem'])
for v in ['before','first','bulk']:
 for op in ['true','false']:
  name=f'cpu-{v}-{op}'
  run(v,name+'.txt',['-test.run=^$','-test.bench=^BenchmarkOrderedSmall$/CompareBy='+op+'/Slots=8/Search$','-test.benchtime=2s','-test.benchmem','-test.cpuprofile='+str(r/(name+'.pb.gz'))])
for i,v in enumerate(['before','bulk','bulk','before','before','bulk']):
 run(v,f'bulk-control-{i}-{v}.txt',['-test.run=^$','-test.bench=^BenchmarkOrderedSmall$/CompareBy=(true|false)/Slots=8/(Build|Retained)$','-test.benchtime=5x','-test.benchmem'],{'RULEIX_ORDERED_HEAP':str(r)})
for i,v in enumerate(['before','bulk','bulk','before','before','bulk']):
 run(v,f'bulk-production-{i}-{v}.txt',['-test.run=^$','-test.bench=^BenchmarkOrderedSmallProduction$/Search100$','-test.benchtime=500ms','-test.benchmem'])
for v in ['before','bulk']:
 dest=r/('heap-'+v);dest.mkdir(exist_ok=True)
 run(v,f'heap-{v}.txt',['-test.run=^$','-test.bench=^BenchmarkOrderedSmall$/CompareBy=(true|false)/Slots=8/Retained$','-test.benchtime=5x','-test.memprofilerate=1'],{'RULEIX_ORDERED_HEAP':str(dest)})
 run(v,f'production-control-{v}.txt',['-test.run=^$','-test.bench=^BenchmarkOrderedSmallProduction$/(Build|Retained)$','-test.benchtime=3x','-test.benchmem','-test.cpuprofile='+str(r/f'prod-{v}.cpu.pb.gz'),'-test.memprofile='+str(r/f'prod-{v}.mem.pb.gz')],{'RULEIX_ORDERED_HEAP':str(dest)})
for i,v in enumerate(['before','bulk','bulk','before']):
 run(v,f'5m-{i}-{v}.txt',['-test.run=^$','-test.bench=^BenchmarkOrderedSmallProduction$/(Build|Search100|Retained)$','-test.benchtime=3x','-test.benchmem'],{'RULEIX_ORDERED_ENTRIES':'5000000'})
run('bulk','bulk-correctness.txt',['-test.run=TestOrderedSmall','-test.v'])
run('bulk','bulk-full-tests.txt',['-test.run=.','-test.count=1'])
