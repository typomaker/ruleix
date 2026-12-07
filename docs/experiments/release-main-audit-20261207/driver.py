import fcntl,hashlib,importlib.util,json,os,subprocess,sys
from pathlib import Path
from types import SimpleNamespace
R=Path('/private/tmp/ruleix-release-main-audit-20261207');REPO=Path('/Users/albertsultanov/Project/ruleix');BASE='a859f9d15e8ff98575d0e7ae4bb2c77fb46491c4';MAIN='f6e355f4427d22470cfe5f19795c2fda8767be2b'
spec=importlib.util.spec_from_file_location('release_audit',REPO/'docs/experiments/release-v0101-compare/run.py');runner=importlib.util.module_from_spec(spec);spec.loader.exec_module(runner)
runner.BASELINE=BASE;runner.CANDIDATE=MAIN;runner.HARNESS=MAIN
patterns=['identical','rotate','unrelated','partial','alternating'];modes=['mixed','tiny','medium','broad','zero','storezero','slotzero','intersectzero',*patterns]
names=[f'BenchmarkProductionBatch/Repeated/{mode}/{width}' for mode in patterns for width in [5,15,100]]+[f'BenchmarkAuditProductionBoundary/{mode}/Width{width}' for mode in modes for width in [16,32,64]]
runner.selection=lambda:names
original_run=runner.public.run

def run(command,target,env):
 if command[:2]==['go','-C'] and '-c' in command:
  directory=Path(command[2]);(directory/'boundary_audit_test.go').write_bytes((R/'boundary_audit_test.go').read_bytes())
 return original_run(command,target,env)
runner.public.run=run
pair=R/'pair';dump=REPO/'.codex/data/production-dump.json';phase=sys.argv[1]
if phase=='prepare':
 subprocess.run(['gofmt','-w',str(R/'boundary_audit_test.go')],check=True);pair.mkdir()
 with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
  fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB);runner.public.prepare(SimpleNamespace(output=pair,baseline=BASE,candidate=MAIN,harness=MAIN),runner.environment(dump))
 p=pair/'prepared.json';d=json.loads(p.read_text());a=(pair/'baseline-src/boundary_audit_test.go').read_bytes();assert a==(pair/'candidate-src/boundary_audit_test.go').read_bytes();d['fixture_sha256']['boundary_audit_test.go']=hashlib.sha256(a).hexdigest();p.write_text(json.dumps(d,indent=2)+'\n')
elif phase=='measure':
 runner.verify_prepared(pair);groups,_=runner.calibrate(pair,runner.environment(dump));assert sum(map(len,groups.values()))==54
 for count,selected in groups.items():
  label='audit-'+str(count);runner.measure(pair,dump,label,count,selected)
  directory=pair/label;a=(directory/'baseline-digest.json.boundary.json').read_bytes();b=(directory/'candidate-digest.json.boundary.json').read_bytes();assert a==b,'Extended workload/result digest mismatch'
else:raise SystemExit('Unknown phase')
