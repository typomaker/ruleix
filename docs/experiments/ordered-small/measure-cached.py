import subprocess,os,json,hashlib
from pathlib import Path
r=Path(__file__).parent;env={**os.environ,'GOMAXPROCS':'1'}
m=json.loads((r/'metadata.json').read_text());m['variants']['cached']['binary_sha256']=hashlib.sha256((r/'cached.test').read_bytes()).hexdigest();(r/'metadata.json').write_text(json.dumps(m,indent=2)+'\n')
def run(v,name,args):
 print(name,flush=True)
 binary={'before':'before-heap','cached':'cached','bulk':'bulk-heap'}[v]
 with (r/name).open('w') as f:subprocess.run([str(r/(binary+'.test')),*args],stdout=f,stderr=subprocess.STDOUT,env=env,check=True)
for i,v in enumerate(['before','cached','cached','before','before','cached']):
 run(v,f'cached-search-{i}-{v}.txt',['-test.run=^$','-test.bench=^BenchmarkOrderedSmall$/CompareBy=(true|false)/Slots=8/Search$','-test.benchtime=500ms','-test.benchmem'])
for i,v in enumerate(['before','cached','cached','before']):
 run(v,f'cached-retained-{i}-{v}.txt',['-test.run=^$','-test.bench=^BenchmarkOrderedSmall$/CompareBy=(true|false)/Slots=8/Retained$','-test.benchtime=5x','-test.benchmem'])
for v in ['before','bulk','cached']:
 run(v,f'alloc-eq-{v}.txt',['-test.run=^$','-test.bench=^BenchmarkOrderedSmall$/CompareBy=true/Slots=8/Search$','-test.benchtime=100000x','-test.memprofilerate=1','-test.memprofile='+str(r/f'alloc-eq-{v}.pb.gz')])
run('cached','cpu-cached-eq.txt',['-test.run=^$','-test.bench=^BenchmarkOrderedSmall$/CompareBy=true/Slots=8/Search$','-test.benchtime=2s','-test.cpuprofile='+str(r/'cpu-cached-eq.pb.gz')])
run('cached','cached-correctness.txt',['-test.run=TestOrderedSmall','-test.v'])
