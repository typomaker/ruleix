import json,subprocess,sys
from pathlib import Path
r=Path('/private/tmp/ruleix-production-path')/sys.argv[1]
subprocess.run(['python3','-B','docs/experiments/dispatch-candidates/snapshot.py',str(r)],check=True)
p=json.loads((r/'snapshot/identity.json').read_text())['parent']
cmd=['python3','-B','/private/tmp/ruleix-production-path/run-observed.py','prepare','--output',str(r/'pair'),'--baseline',p,'--candidate',p,'--harness','f6e355f4427d22470cfe5f19795c2fda8767be2b','--snapshot',str(r/'snapshot')]
for f in ['adaptive_batch_benchmark_test.go','adaptive_small_benchmark_test.go','adaptive_prefix_benchmark_test.go','adaptive_missing_benchmark_test.go','redundant_eq_benchmark_test.go','redundant_miss_benchmark_test.go','redundant_production_miss_test.go','redundant_nonanchor_benchmark_test.go','redundant_typed_miss_benchmark_test.go','redundant_between_benchmark_test.go','redundant_between_prefix_benchmark_test.go','redundant_grouping_benchmark_test.go','redundant_scope_benchmark_test.go','redundant_tiny_benchmark_test.go']:
 if Path(f).exists():cmd+=['--native-fixture',str(Path(f).resolve())]
subprocess.run(cmd,check=True)
