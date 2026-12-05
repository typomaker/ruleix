import subprocess,os,json,hashlib,shutil
from pathlib import Path
r=Path(__file__).parent;source=r/'feature';env={**os.environ,'GOMAXPROCS':'2'}
assert (r/'accept-native-search-5m-3-baseline.txt').read_text().rstrip().endswith('PASS')
def run(cmd,name,cwd=source):
 print(name,flush=True)
 with (r/name).open('w') as f:subprocess.run(cmd,cwd=cwd,env=env,stdout=f,stderr=subprocess.STDOUT,check=True)
run(['gofmt','-w','native_cache.go','compare_by.go'],'format-followup.txt')
run(['python3',str(r/'checkpoint.py'),'compact'],'compact-revision.txt')
shutil.copyfile(source/'native_context_benchmark_test.go',r/'before/native_context_benchmark_test.go')
run(['go','test','-c','-o',str(r/'baseline-followup.test'),'.'],'baseline-followup-build.txt',r/'before')
run(['go','test','-c','-o',str(r/'compact.test'),'.'],'compact-build.txt')
run([str(r/'compact.test'),'-test.run=^TestNative','-test.count=1'],'compact-tests.txt')
meta={'candidate':json.loads((r/'compact-metadata.json').read_text())['revision'],'baseline':'ca9231cc5db97bfa6d3a073ceaf57f3e5bc00836','binaries':{n:hashlib.sha256((r/(n+'.test')).read_bytes()).hexdigest() for n in ['baseline-followup','compact','accepted']}}
(r/'followup-metadata.json').write_text(json.dumps(meta,indent=2)+'\n')
# All builds/checks finish before either timed script begins.
subprocess.run(['python3',str(r/'profile-final.py')],cwd=source,env=env,check=True)
subprocess.run(['python3',str(r/'followup.py')],cwd=source,env=env,check=True)
