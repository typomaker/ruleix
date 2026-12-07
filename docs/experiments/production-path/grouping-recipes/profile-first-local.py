import fcntl,subprocess
from pathlib import Path
R=Path('/private/tmp/ruleix-production-path');r=R/'grouping-first/pair'
for label,pattern,n in [
 ('profile-local-first','^BenchmarkRedundantMiss$/^Source64$/^Width100$/^first$',200000),
 ('profile-local-intersection','^BenchmarkRedundantMiss$/^Source64$/^Width100$/^intersection$',200000),
 ('profile-repeated-store','^BenchmarkProductionBatch$/^Repeated$/^storezero$/^5$',200000)]:
 subprocess.run(['python3','-B',str(R/'run-observed.py'),'measure','--output',str(r),'--dump',str(Path('.codex/data/production-dump.json').resolve()),'--suite','profile','--label',label,'--iterations',str(n),'--pattern',pattern],check=True)
 with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
  fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
  for v in ['baseline','candidate']:
   for name,args in [('top',['-top','-nodecount=50']),('local-functions',['-list=rankChildren|lookupPlanningBitmap|searchBatch|lookupLocal'])]:
    p=subprocess.run(['go','tool','pprof',*args,str(r/(v+'.test')),str(r/label/(v+'.cpu'))],stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True)
    (r/label/(v+'-'+name+'.txt')).write_text(p.stdout)
with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
 fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
 for v in ['baseline','candidate']:
  p=subprocess.run(['go','tool','nm','-size',str(r/(v+'.test'))],capture_output=True,text=True,check=True)
  (r/(v+'-dictionary-and-local-symbols.txt')).write_text('\n'.join(x for x in p.stdout.splitlines() if '.dict.Index[' in x or 'go.shape.[7]int' in x and any(s in x for s in ['rankChildren','searchBatch','lookupPlanningBitmap']))+'\n')
  p=subprocess.run(['go','tool','objdump','-s',r'go.shape.\[7\]int.*(rankChildren|searchBatch|lookupPlanningBitmap)',str(r/(v+'.test'))],capture_output=True,text=True,check=True)
  (r/(v+'-local-asm.txt')).write_text(p.stdout)
print('FIRST LOCAL PROFILES FINISHED',flush=True)
