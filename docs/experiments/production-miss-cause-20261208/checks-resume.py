import fcntl,hashlib,json,os,subprocess,time
from pathlib import Path
R=Path('/private/tmp/ruleix-miss-cause-20261208');REPO=Path('/Users/albertsultanov/Project/ruleix');d=R/'checks';env=dict(os.environ,GOMAXPROCS='4',RULEIX_PRODUCTION_DUMP=str(REPO/'.codex/data/production-dump.json'))
old=json.loads((d/'results.json').read_text());assert [x['label'] for x in old]==['test','vet','lint'] and old[-1]['exit_code']==3;(d/'results-initial.json').write_text(json.dumps(old)+'\n');(d/'lint.txt').rename(d/'lint-v1.txt');records=old[:2]
for name,expected in json.loads((R/'nil-working/prepared.json').read_text())['candidate']['production_sha256'].items():assert hashlib.sha256((REPO/name).read_bytes()).hexdigest()==expected,name
commands=[('lint',['/private/tmp/ruleix-cardinality-build/bin/golangci-lint','run','--timeout=5m']),('race',['go','test','-race','-count=1','-run','Test(NodeCacheReset|LocalCloseResetsNodeCachesAndReturnsInternalContext|ResetLocalReturnsCachedBitmapsToScratchPool|LocalContextsCanBeAcquiredAndClosedConcurrently)','.']),('diff-coverage',['python3','docs/experiments/cardinality-work/diff_coverage.py','--base','HEAD','--profile',str(d/'coverage.out')]),('diff-check',['git','diff','--check'])]
with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
 fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
 for label,cmd in commands:
  print('START',label,flush=True);start=time.time()
  with (d/(label+'.txt')).open('w') as stream:result=subprocess.run(cmd,cwd=REPO,env=env,stdout=stream,stderr=subprocess.STDOUT)
  records.append({'label':label,'command':cmd,'seconds':time.time()-start,'exit_code':result.returncode});(d/'results.json').write_text(json.dumps(records)+'\n')
  print('DONE',label,result.returncode,flush=True)
  if result.returncode:raise SystemExit(result.returncode)
print('All source checks passed; initial PATH linter failure preserved',flush=True)
