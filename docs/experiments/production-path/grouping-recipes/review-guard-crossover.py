import fcntl,subprocess
from pathlib import Path
R=Path('/private/tmp/ruleix-production-path');phase='grouping-guard-return';r=R/phase/'pair'
names=['BenchmarkRedundantGrouping/Groups15/Width128/contiguous','BenchmarkRedundantGrouping/Groups15/Width64/interleaved','BenchmarkRedundantGrouping/Groups15/Width64/range-miss','BenchmarkRedundantGrouping/Groups8/Width128/contiguous','BenchmarkRedundantGrouping/Groups8/Width128/interleaved','BenchmarkRedundantGrouping/Groups8/Width128/nil-mix']
subprocess.run(['python3','-B',str(R/'measure.py'),phase,'reproduce-crossover','100000',*names],check=True)
for label,pattern in [('profile-g15-64','^BenchmarkRedundantGrouping$/^Groups15$/^Width64$/^interleaved$'),('profile-g15-128','^BenchmarkRedundantGrouping$/^Groups15$/^Width128$/^contiguous$')]:
 subprocess.run(['python3','-B',str(R/'run-observed.py'),'measure','--output',str(r),'--dump',str(Path('.codex/data/production-dump.json').resolve()),'--suite','profile','--label',label,'--iterations','400000','--pattern',pattern],check=True)
 with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
  fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
  for v in ['baseline','candidate']:
   for name,args in [('top',['-top','-nodecount=50']),('group-functions',['-list=batchPreparePostingGroups|batchDiversePostingChunk|batchSpreadPostingDiversity|searchBatchChunk'])]:
    p=subprocess.run(['go','tool','pprof',*args,str(r/(v+'.test')),str(r/label/(v+'.cpu'))],stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
    (r/label/(v+'-'+name+'.txt')).write_text(p.stdout)
print('CROSSOVER REPRODUCTION AND PROFILES FINISHED',flush=True)
