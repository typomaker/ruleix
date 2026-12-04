import subprocess,os,json,hashlib
from pathlib import Path
root=Path(__file__).parent
env={**os.environ,'GOMAXPROCS':'1'}
meta=json.loads((root/'metadata.json').read_text())
for v in ['before','first']:meta['variants'][v]['binary_sha256']=hashlib.sha256((root/(v+'.test')).read_bytes()).hexdigest()
(root/'metadata.json').write_text(json.dumps(meta,indent=2)+'\n')
def run(v,name,args):
 print(name,flush=True)
 with (root/name).open('w') as f:subprocess.run([str(root/(v+'.test')),*args],stdout=f,stderr=subprocess.STDOUT,env=env,check=True)
for i,v in enumerate(['before','first','first','before','before','first']):
 run(v,f'search-{i}-{v}.txt',['-test.run=^$','-test.bench=^BenchmarkOrderedSmall$/CompareBy=(true|false)/Slots=(1|8|32|128)/Search$','-test.benchtime=300ms','-test.benchmem'])
for v in ['before','first']:
 for mode in ['Search','Build','Retained']:
  run(v,f'profile-{v}-{mode}.txt',['-test.run=^$','-test.bench=^BenchmarkOrderedSmall$/CompareBy=(true|false)/Slots=8/'+mode+'$','-test.benchtime='+('2s' if mode=='Search' else '5x'),'-test.benchmem','-test.cpuprofile='+str(root/f'{v}-{mode}.cpu.pb.gz'),'-test.memprofile='+str(root/f'{v}-{mode}.mem.pb.gz'),'-test.memprofilerate=1'])
for i,v in enumerate(['before','first','first','before','before','first']):
 run(v,f'production-{i}-{v}.txt',['-test.run=^$','-test.bench=^BenchmarkOrderedSmallProduction$/Search100$','-test.benchtime=500ms','-test.benchmem'])
run('first','correctness.txt',['-test.run=TestOrderedSmall','-test.v'])
