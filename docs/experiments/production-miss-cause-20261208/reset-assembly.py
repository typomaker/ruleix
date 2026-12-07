import fcntl,importlib.util
from pathlib import Path
R=Path('/private/tmp/ruleix-miss-cause-20261208');REPO=Path('/Users/albertsultanov/Project/ruleix')
spec=importlib.util.spec_from_file_location('r',REPO/'docs/experiments/release-v0101-compare/run.py');r=importlib.util.module_from_spec(spec);spec.loader.exec_module(r);env=r.environment(REPO/'.codex/data/production-dump.json');d=R/'reset-assembly';d.mkdir()
with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
 fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
 for v in ['baseline','candidate']:
  r.public.run(['go','tool','objdump','-s',r'ruleix\.\(\*localNodeCache\)\.reset',str(R/'clock-pair'/(v+'.test'))],d/(v+'.txt'),env)
