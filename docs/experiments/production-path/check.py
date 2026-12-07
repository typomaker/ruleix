import fcntl,os,subprocess,sys,json,time
from pathlib import Path
r=Path('/private/tmp/ruleix-production-path')/sys.argv[1]
env=dict(os.environ,RULEIX_PRODUCTION_DUMP=str(Path('.codex/data/production-dump.json').resolve()))
confirmation=r/'pair/confirm-combined/run-latency-significance.json'
if not confirmation.exists():confirmation=r/'pair/confirm/run-latency-significance.json'
if confirmation.exists() and any(x['state']=='slower' for x in json.loads(confirmation.read_text())):
 raise SystemExit('Latency confirmation still flags a slowdown; profile/correct it before final code checks.')
with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
 fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
 commands=[]
 def run(cmd,name):
  started=time.time()
  with open(r/name,'w') as out:p=subprocess.run(cmd,env=env,stdout=out,stderr=subprocess.STDOUT)
  commands.append({'command':cmd,'output':name,'exit_code':p.returncode,'seconds':time.time()-started})
  (r/'check-commands.json').write_text(json.dumps(commands,indent=2)+'\n')
  if p.returncode:raise RuntimeError(name+': '+(r/name).read_text()[-4000:])
 subprocess.run(['gofmt','-w','batch_redundant_eq_test.go','batch_redundant_route_test.go','redundant_nonanchor_benchmark_test.go','redundant_miss_benchmark_test.go','redundant_typed_miss_benchmark_test.go'],check=True)
 # Include new production files in diff coverage without staging unrelated work.
 for f in Path('.').glob('*.go'):
  if f.name.startswith('batch_equality_prefix'):subprocess.run(['git','add','--',str(f)],check=True)
 run(['go','test','-count=1','-covermode=atomic','-coverprofile='+str(r/'coverage.out'),'./...'],'tests.txt')
 import json
 base=json.loads((r/'snapshot/identity.json').read_text())['parent']
 run(['python3','-B','docs/experiments/cardinality-work/diff_coverage.py','--base',base,'--profile',str(r/'coverage.out')],'diff-coverage.txt')
 run(['go','vet','./...'],'vet.txt')
 run(['/private/tmp/ruleix-cardinality-build/bin/golangci-lint','run','./...'],'lint.txt')
 run(['go','test','-race','-count=1','-run','TestRedundant|TestOrderedAllCaptureScalarRedundant|TestProductionRedundant|TestBetweenCapturedConcurrentPublicSearch|TestAdaptiveConcurrentPublicSearch','./...'],'race.txt')
print('FULL CHECKS PASSED',flush=True)
