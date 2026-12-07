import fcntl,json,shutil,subprocess
from pathlib import Path
R=Path('/private/tmp/ruleix-production-path');r=R/'grouping-collision-bounded';r.mkdir();shutil.copytree(R/'grouping-first/snapshot',r/'snapshot')
with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
 fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
 subprocess.run(['gofmt','-w',str(R/'redundant_grouping_collision_benchmark_test.go')],check=True)
p=json.loads((r/'snapshot/identity.json').read_text())['parent']
cmd=['python3','-B',str(R/'run-observed.py'),'prepare','--output',str(r/'pair'),'--baseline',p,'--candidate',p,'--harness','f6e355f4427d22470cfe5f19795c2fda8767be2b','--snapshot',str(r/'snapshot')]
for f in ['adaptive_batch_benchmark_test.go','adaptive_small_benchmark_test.go','adaptive_prefix_benchmark_test.go','adaptive_missing_benchmark_test.go','redundant_eq_benchmark_test.go','redundant_miss_benchmark_test.go','redundant_production_miss_test.go','redundant_nonanchor_benchmark_test.go','redundant_typed_miss_benchmark_test.go','redundant_between_benchmark_test.go','redundant_between_prefix_benchmark_test.go','redundant_grouping_benchmark_test.go']:
 if Path(f).exists():cmd+=['--native-fixture',str(Path(f).resolve())]
cmd+=['--native-fixture',str(R/'redundant_grouping_collision_benchmark_test.go')]
subprocess.run(cmd,check=True)
subprocess.run(['python3','-B',str(R/'measure.py'),r.name,'screen','10000','BenchmarkRedundantGroupingCollision'],check=True)
