import fcntl,importlib.util,subprocess,json,time
from pathlib import Path
R=Path('/private/tmp/ruleix-miss-cause-20261208');REPO=Path('/Users/albertsultanov/Project/ruleix');d=R/'final-assembly';d.mkdir()
spec=importlib.util.spec_from_file_location('r',REPO/'docs/experiments/release-v0101-compare/run.py');r=importlib.util.module_from_spec(spec);spec.loader.exec_module(r);env=r.environment(REPO/'.codex/data/production-dump.json');records=[]
with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
 fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
 for variant in ['move-shared','move-reset','nil-cache','nil-working']:
  for v in ['baseline','candidate']:
   cmd=['go','tool','objdump','-s',r'ruleix\.\(\*(localNodeCache|bitmapPool)\)\.(reset|resetLocal)$',str(R/variant/(v+'.test'))]
   records.append(r.public.run(cmd,d/(variant+'-'+v+'.txt'),env))
(d/'metadata.json').write_text(json.dumps(records)+'\n')
subprocess.run(['python3',str(R/'symbols.py')],check=True)
