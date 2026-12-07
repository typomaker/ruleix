import fcntl,importlib.util,json,os,shutil,sys,time
from pathlib import Path
from types import SimpleNamespace
R=Path('/private/tmp/ruleix-miss-localization-20261207');REPO=Path('/Users/albertsultanov/Project/ruleix');OLD=Path('/private/tmp/ruleix-release-main-20261207');BASE='a859f9d15e8ff98575d0e7ae4bb2c77fb46491c4';MAIN='f6e355f4427d22470cfe5f19795c2fda8767be2b'
spec=importlib.util.spec_from_file_location('runner',REPO/'docs/experiments/release-v0101-compare/run.py');runner=importlib.util.module_from_spec(spec);spec.loader.exec_module(runner)
BASE=os.environ.get('RULEIX_LOCALIZATION_BASE',BASE);runner.BASELINE=BASE;runner.CANDIDATE=sys.argv[1];runner.HARNESS=MAIN
original=runner.public.run
extras=['lifecycle_probe_test.go','redundant_production_miss_test.go']
def run(cmd,target,env):
 if cmd[:2]==['go','-C'] and '-c' in cmd:
  for n in extras:shutil.copyfile(OLD/n,Path(cmd[2])/n)
  if os.environ.get('RULEIX_SPLIT_RANKED') and Path(cmd[2]).name=='candidate-src':shutil.copyfile(R/'split-index_search.go',Path(cmd[2])/'index_search.go')
 return original(cmd,target,env)
runner.public.run=run
label=sys.argv[2];pair=R/label;dump=REPO/'.codex/data/production-dump.json';pair.mkdir()
with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
 fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB);runner.public.prepare(SimpleNamespace(output=pair,baseline=BASE,candidate=runner.CANDIDATE,harness=MAIN),runner.environment(dump))
import hashlib
p=pair/'prepared.json';d=json.loads(p.read_text())
for n in extras:d['fixture_sha256'][n]=hashlib.sha256((pair/'baseline-src'/n).read_bytes()).hexdigest()
p.write_text(json.dumps(d)+'\n')
names=[f'BenchmarkProductionBatch/Repeated/{m}/{w}' for m,w in [('zero',1),('zero',5),('zero',15),('storezero',1),('slotzero',5)]]
if os.environ.get('RULEIX_MISS_SINGLE_ONLY'):names=[n for n in names if n.endswith('/1')]
runner.measure(pair,dump,'miss',500000,names)
rows=json.loads((pair/'miss/run-summary.json').read_text());print('RESULT',label,json.dumps([x for x in rows if x['unit']=='ns/op']),flush=True)

if os.environ.get('RULEIX_SPLIT_RANKED'):
 runner.measure(pair,dump,'hits',5000,['BenchmarkProductionBatch/Fresh/mixed/100','BenchmarkProductionBatch/Repeated/mixed/1','BenchmarkProductionBatch/Repeated/mixed/5','BenchmarkProductionBatch/Repeated/tiny/5','BenchmarkProductionBatch/Repeated/broad/1','BenchmarkProductionBatch/Repeated/broad/15'])
