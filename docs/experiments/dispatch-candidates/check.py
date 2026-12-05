import fcntl,json,os,subprocess,sys
lock=open("/private/tmp/ruleix-benchmark.lock","a")
fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
from pathlib import Path
root=Path(sys.argv[1]).resolve()
env=dict(os.environ,RULEIX_PRODUCTION_DUMP=str(Path('.codex/data/production-dump.json').resolve()))
def run(cmd,name):
 p=subprocess.run(cmd,env=env,text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
 (root/name).write_text(p.stdout)
 if p.returncode:raise RuntimeError(name+': '+p.stdout[-5000:])
base=json.loads((root/'snapshot/identity.json').read_text())['parent']
run(['go','test','-count=1','-covermode=atomic','-coverprofile='+str(root/'coverage.out'),'./...'],'tests.txt')
run(['python3','-B','docs/experiments/cardinality-work/diff_coverage.py','--base',base,'--profile',str(root/'coverage.out')],'diff-coverage.txt')
run(['go','vet','./...'],'vet.txt')
run([os.environ.get('RULEIX_LINT_BIN','golangci-lint'),'run','./...'],'lint.txt')
print('CHECKS PASSED',flush=True)
