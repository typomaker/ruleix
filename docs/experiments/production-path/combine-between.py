import fcntl,hashlib,json,re,shutil,subprocess
from pathlib import Path
r=Path('/private/tmp/ruleix-production-path/between-final/pair');out=r/'confirm-combined';out.mkdir()
records=[];identity=None
for label in ['confirm','confirm-repeat']:
 meta=json.loads((r/label/'metadata.json').read_text());ids={v:meta['prepared'][v]['binary_sha256'] for v in ['baseline','candidate']}
 if identity is not None:assert ids==identity
 identity=ids
 for p in (r/label).glob('run-*-*.txt'):
  m=re.fullmatch(r'run-(\d+)-(baseline|candidate)\.txt',p.name)
  if not m:continue
  index=int(m[1])+(12 if label=='confirm-repeat' else 0);target=out/f'run-{index}-{m[2]}.txt';shutil.copyfile(p,target)
  records.append({'path':target.name,'source':label+'/'+p.name,'sha256':hashlib.sha256(p.read_bytes()).hexdigest()})
(out/'metadata.json').write_text(json.dumps({'binary_sha256':identity,'iterations':100000,'reason':'One predeclared independent reproduction of the newly flagged production miss, same exact binaries, full pattern and interleaving; combine all 12 samples per variant without dropping original flags.','runs':records},indent=2)+'\n')
with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
 fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
 for script,args in [('docs/experiments/cardinality-work/summarize.py',[str(out),'run']),('docs/experiments/public-production/significance.py',[str(out)])]:subprocess.run(['python3','-B',script,*args],check=True)
