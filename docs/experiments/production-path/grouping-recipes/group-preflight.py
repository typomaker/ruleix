import fcntl,subprocess
from pathlib import Path
r=Path('/private/tmp/ruleix-production-path/group-preflight');r.mkdir()
with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
 fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
 subprocess.run(['gofmt','-w','search_batch.go','batch_posting_groups.go','redundant_grouping_benchmark_test.go'],check=True)
 for cmd,name in [(['go','test','-count=1','-run','TestOrderedAllCaptureScalarRedundantGrouping','./...'],'tests.txt'),(['/private/tmp/ruleix-cardinality-build/bin/golangci-lint','run','./...'],'lint.txt')]:
  with open(r/name,'w') as stream:subprocess.run(cmd,stdout=stream,stderr=subprocess.STDOUT,check=True)
