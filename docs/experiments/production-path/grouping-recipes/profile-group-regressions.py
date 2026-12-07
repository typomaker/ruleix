import fcntl,subprocess
from pathlib import Path
R=Path('/private/tmp/ruleix-production-path');r=R/'grouping-prefix/pair'
for label,pattern,n,driver in [
 ('profile-g3-short','^BenchmarkRedundantGrouping$/^Groups3$/^Width16$/^contiguous$',2000000,'run-observed.py'),
 ('profile-local-missing','^BenchmarkRedundantMiss$/^Source80$/^Width100$/^missing$',500000,'run-observed.py'),
 ('profile-tiny-trace','^BenchmarkProductionBatch$/^Repeated$/^tiny$/^15$',200000,'run-traced.py')]:
 subprocess.run(['python3','-B',str(R/driver),'measure','--output',str(r),'--dump',str(Path('.codex/data/production-dump.json').resolve()),'--suite','profile','--label',label,'--iterations',str(n),'--pattern',pattern],check=True)
 with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
  fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
  for v in ['baseline','candidate']:
   for name,args in [('unfiltered-top',['-top','-nodecount=50']),('group-functions',['-list=batchHashPostingGroups|batchMixedPostingGroups']),('search-functions',['-list=searchBatch|searchShortBatch'])]:
    p=subprocess.run(['go','tool','pprof',*args,str(r/(v+'.test')),str(r/label/(v+'.cpu'))],stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
    (r/label/(v+'-'+name+'.txt')).write_text(p.stdout)
print('REGRESSION PROFILES FINISHED',flush=True)
