import fcntl,hashlib,importlib.util,json,os,shutil,subprocess
from pathlib import Path
R=Path('/private/tmp/ruleix-build-heap-audit-20261208');REPO=Path('/Users/albertsultanov/Project/ruleix');source=R/'census-source';shutil.copytree(R/'source',source)
for n in ['census_internal_test.go','census_external_test.go']:
 subprocess.run(['gofmt','-w',str(R/n)],check=True);shutil.copyfile(R/n,source/n)
spec=importlib.util.spec_from_file_location('public',REPO/'docs/experiments/public-production/run.py');public=importlib.util.module_from_spec(spec);spec.loader.exec_module(public);env=dict(os.environ,GOMAXPROCS='1',GOGC='100',RULEIX_PRODUCTION_DUMP=str(REPO/'.codex/data/production-dump.json'));records=[]
with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
 fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB);records.append(public.run(['go','-C',str(source),'test','-c','-o',str(R/'census.test')],R/'census-build.txt',env));records.append(public.run([str(R/'census.test'),'-test.run=^TestBuildHeapCensus$','-test.v'],R/'census-run.txt',env))
expected=json.loads((R/'prepared.json').read_text())['production_sha256'];assert expected=={p.name:public.digest(p) for p in source.glob('*.go') if not p.name.endswith('_test.go')}
(R/'census-commands.json').write_text(json.dumps(records)+'\n')
