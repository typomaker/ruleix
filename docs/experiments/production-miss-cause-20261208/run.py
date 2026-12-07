import fcntl,hashlib,importlib.util,json,os,shutil,sys
from pathlib import Path
from types import SimpleNamespace
R=Path('/private/tmp/ruleix-miss-cause-20261208');REPO=Path('/Users/albertsultanov/Project/ruleix');OLD=Path('/private/tmp/ruleix-release-main-20261207');BASE='fb79e4e9';MAIN='f6e355f4427d22470cfe5f19795c2fda8767be2b'
spec=importlib.util.spec_from_file_location('r',REPO/'docs/experiments/release-v0101-compare/run.py');r=importlib.util.module_from_spec(spec);spec.loader.exec_module(r)
r.BASELINE=r.public.git('rev-parse',BASE).decode().strip();r.CANDIDATE=MAIN;r.HARNESS=MAIN
original=r.public.run
extras={n:(OLD/n).read_bytes() for n in ['lifecycle_probe_test.go','redundant_production_miss_test.go']};extras['clock_probe_test.go']=(R/'clock_probe_test.go').read_bytes()
def run(cmd,target,env):
 if cmd[:2]==['go','-C'] and '-c' in cmd:
  for n,data in extras.items():(Path(cmd[2])/n).write_bytes(data)
 return original(cmd,target,env)
r.public.run=run
phase=sys.argv[1];pair=R/'clock-pair';dump=REPO/'.codex/data/production-dump.json'
if phase=='prepare':
 pair.mkdir()
 with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
  fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB);r.public.prepare(SimpleNamespace(output=pair,baseline=r.BASELINE,candidate=MAIN,harness=MAIN),r.environment(dump))
 p=pair/'prepared.json';d=json.loads(p.read_text());d['fixture_sha256'].update({n:hashlib.sha256(data).hexdigest() for n,data in extras.items()});p.write_text(json.dumps(d)+'\n')
elif phase=='measure':
 r.verify_prepared(pair)
 names=[f'BenchmarkProductionMissClock/{mode}/{clock}' for mode in ['zero','storezero'] for clock in ['inner','outer']]+[f'BenchmarkProductionBatch/Repeated/{mode}/1' for mode in ['zero','storezero']]
 r.measure(pair,dump,'clock-controls',500000,names)
elif phase=='profile':
 r.profile(pair,dump,'outer-profile',5000000,'BenchmarkProductionMissClock/zero/outer')
else:raise SystemExit(phase)
