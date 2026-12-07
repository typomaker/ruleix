import fcntl,json,shutil,subprocess,sys
from pathlib import Path
R=Path('/private/tmp/ruleix-production-path');phase=sys.argv[1];r=R/(phase+'-collision');r.mkdir();shutil.copytree(R/phase/'snapshot',r/'snapshot')
with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
 fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
 subprocess.run(['gofmt','-w',str(Path('redundant_grouping_collision_benchmark_test.go').resolve())],check=True)
p=json.loads((r/'snapshot/identity.json').read_text())['parent']
cmd=['python3','-B',str(R/'run-observed.py'),'prepare','--output',str(r/'pair'),'--baseline',p,'--candidate',p,'--harness','f6e355f4427d22470cfe5f19795c2fda8767be2b','--snapshot',str(r/'snapshot')]
for f in ['adaptive_batch_benchmark_test.go','adaptive_small_benchmark_test.go','adaptive_prefix_benchmark_test.go','adaptive_missing_benchmark_test.go','redundant_eq_benchmark_test.go','redundant_miss_benchmark_test.go','redundant_production_miss_test.go','redundant_nonanchor_benchmark_test.go','redundant_typed_miss_benchmark_test.go','redundant_between_benchmark_test.go','redundant_between_prefix_benchmark_test.go','redundant_grouping_benchmark_test.go']:
 if Path(f).exists():cmd+=['--native-fixture',str(Path(f).resolve())]
cmd+=['--native-fixture',str(Path('redundant_grouping_collision_benchmark_test.go').resolve())]
subprocess.run(cmd,check=True)
subprocess.run(['python3','-B',str(R/'measure.py'),r.name,'screen','10000','BenchmarkRedundantGroupingCollision'],check=True)

subprocess.run(['python3','-B',str(R/'measure.py'),r.name,'confirm','100000','BenchmarkRedundantGroupingCollision'],check=True)
