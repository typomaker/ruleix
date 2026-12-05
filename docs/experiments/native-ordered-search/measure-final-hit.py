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
for i,v in enumerate(['baseline','final','final','baseline','baseline','final']):
 for name,pattern in [
  ('AllEQ1','^BenchmarkNativeConsumers$/^AllEQ$/^Slots=1$/^Batch=100$/^Unique=false$'),
  ('AllAlias1','^BenchmarkNativeConsumers$/^AllAlias$/^Slots=1$/^Batch=100$/^Unique=false$')]:
  run(v,f'final-hit-{name}-{i}-{v}.txt',['-test.run=^$','-test.bench='+pattern,'-test.benchtime=1s','-test.benchmem'])
