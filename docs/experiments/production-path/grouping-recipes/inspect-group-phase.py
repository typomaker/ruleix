import fcntl,subprocess,sys
from pathlib import Path
r=Path('/private/tmp/ruleix-production-path')/sys.argv[1]/'pair/profile-contiguous'
with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
 fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
 for v in ['baseline','candidate']:
  for name,pattern in [('groups','batchMixedPostingGroups'),('chunk','searchBatchChunk')]:
   p=subprocess.run(['go','tool','pprof','-list='+pattern,str(r.parent/(v+'.test')),str(r/(v+'.cpu'))],stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
   (r/(v+'-'+name+'.txt')).write_text(p.stdout)
  p=subprocess.run(['go','tool','objdump','-s','searchBatchChunk$|batchMixedPostingGroups$',str(r.parent/(v+'.test'))],stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,check=True)
  (r/(v+'-frames.txt')).write_text('\n'.join(x for x in p.stdout.splitlines() if x.startswith('TEXT ') or 'SUB $' in x)+'\n')
