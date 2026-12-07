import fcntl,subprocess
from pathlib import Path
R=Path('/private/tmp/ruleix-production-path');r=R/'grouping-guard-return-collision/pair';label='profile-colliding-empty'
subprocess.run(['python3','-B',str(R/'run-observed.py'),'measure','--output',str(r),'--dump',str(Path('.codex/data/production-dump.json').resolve()),'--suite','profile','--label',label,'--iterations','200000','--pattern','^BenchmarkRedundantGroupingCollision$/^Width128$/^colliding$/^empty$'],check=True)
with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
 fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
 for v in ['baseline','candidate']:
  for name,args in [('top',['-top','-nodecount=50']),('group-functions',['-list=batchPreparePostingGroups|batchDiversePostingChunk|batchArrangeHashedPostingGroups|searchBatchChunk'])]:
   p=subprocess.run(['go','tool','pprof',*args,str(r/(v+'.test')),str(r/label/(v+'.cpu'))],stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
   (r/label/(v+'-'+name+'.txt')).write_text(p.stdout)
print('GUARDED COLLISION PROFILES FINISHED',flush=True)
