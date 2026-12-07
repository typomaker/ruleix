import fcntl,subprocess,sys
from pathlib import Path
r=Path('/private/tmp/ruleix-production-path')/sys.argv[1]/'pair'/sys.argv[2]
with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
 fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
 for variant in ['baseline','candidate']:
  for label,args in [('top',['-top','-nodecount=40']),('eq',['-list=applyBatchMasks'])]:
   p=subprocess.run(['go','tool','pprof',*args,str(r.parent/(variant+'.test')),str(r/(variant+'.cpu'))],text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,check=True)
   (r/(variant+'-unfiltered-'+label+'.txt')).write_text(p.stdout)
