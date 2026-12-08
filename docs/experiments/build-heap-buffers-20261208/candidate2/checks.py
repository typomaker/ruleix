import fcntl,hashlib,json,os,subprocess,time,shutil
from pathlib import Path
R=Path('/private/tmp/ruleix-build-heap-experiments-20261208/candidate2');REPO=Path('/Users/albertsultanov/Project/ruleix');d=R/'checks';d.mkdir();env=dict(os.environ,GOMAXPROCS='4',RULEIX_PRODUCTION_DUMP=str(REPO/'.codex/data/production-dump.json'));records=[]
prepared=json.loads((R/'pair/prepared.json').read_text())
for name,expected in prepared['candidate']['production_sha256'].items():assert hashlib.sha256((REPO/name).read_bytes()).hexdigest()==expected,name
shutil.copyfile(REPO/'.git/index',d/'coverage.index') if (REPO/'.git').is_dir() else None
coverage_env=dict(env,GIT_INDEX_FILE=str(d/'coverage.index'))
subprocess.run(['git','add','-N','equality_build_buffers.go'],cwd=REPO,env=coverage_env,check=True)
(d/'test-source-sha256.json').write_text(json.dumps({p.name:hashlib.sha256(p.read_bytes()).hexdigest() for p in REPO.glob('*_test.go')})+'\n')
commands=[('test',['go','test','-count=1','-coverprofile='+str(d/'coverage.out'),'./...']),('vet',['go','vet','./...']),('lint',['/private/tmp/ruleix-cardinality-build/bin/golangci-lint','run','--timeout=5m']),('race',['go','test','-race','-count=1','-run','Test(EqualityBuildBuffers|EqualityBuildWrapper|EqualitySourceCount|EqualityClassAssignment|IntegratedIdentity|.*Concurrent.*|.*Rebuild.*)','.']),('diff-coverage',['python3','docs/experiments/cardinality-work/diff_coverage.py','--base','HEAD','--profile',str(d/'coverage.out')]),('diff-check',['git','diff','--check'])]
with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
 fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
 for label,cmd in commands:
  print('START',label,flush=True);start=time.time()
  with (d/(label+'.txt')).open('w') as stream:result=subprocess.run(cmd,cwd=REPO,env=coverage_env if label=='diff-coverage' else env,stdout=stream,stderr=subprocess.STDOUT)
  records.append({'label':label,'command':cmd,'seconds':time.time()-start,'exit_code':result.returncode});(d/'results.json').write_text(json.dumps(records)+'\n')
  print('DONE',label,result.returncode,flush=True)
  if result.returncode:raise SystemExit(result.returncode)
print('All source checks passed',flush=True)
