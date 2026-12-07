import fcntl,subprocess
from pathlib import Path
R=Path('/private/tmp/ruleix-production-path');phase='grouping-crossover';r=R/phase/'pair'
names=['BenchmarkRedundantGrouping/Groups3/Width16/interleaved','BenchmarkRedundantGrouping/Groups7/Width64/contiguous','BenchmarkRedundantGrouping/Groups7/Width64/interleaved','BenchmarkRedundantGrouping/Groups7/Width64/range-miss','BenchmarkRedundantGrouping/Groups8/Width128/contiguous','BenchmarkRedundantGrouping/Groups8/Width128/nil-mix','BenchmarkRedundantGrouping/Groups8/Width16/interleaved','BenchmarkRedundantGrouping/Groups8/Width64/contiguous']
subprocess.run(['python3','-B',str(R/'measure.py'),phase,'reproduce','100000',*names],check=True)
for label,pattern,n in [('profile-g8-contiguous','^BenchmarkRedundantGrouping$/^Groups8$/^Width128$/^contiguous$',400000),('profile-g7-interleaved','^BenchmarkRedundantGrouping$/^Groups7$/^Width64$/^interleaved$',600000)]:
 subprocess.run(['python3','-B',str(R/'run-observed.py'),'measure','--output',str(r),'--dump',str(Path('.codex/data/production-dump.json').resolve()),'--suite','profile','--label',label,'--iterations',str(n),'--pattern',pattern],check=True)
 with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
  fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
  for v in ['baseline','candidate']:
   for name,args in [('top',['-top','-nodecount=50']),('group-functions',['-list=batchPreparePostingGroups|batchDiversePostingChunk|batchSpreadPostingDiversity|batchArrangeHashedPostingGroups|searchBatchChunk'])]:
    p=subprocess.run(['go','tool','pprof',*args,str(r/(v+'.test')),str(r/label/(v+'.cpu'))],stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
    (r/label/(v+'-'+name+'.txt')).write_text(p.stdout)
print('CROSSOVER REVIEW FINISHED',flush=True)
