import fcntl,subprocess,sys
from pathlib import Path
root=Path(sys.argv[1]).resolve();pair=root/'pair'
case=sys.argv[2] if len(sys.argv)>2 else 'source-64/100'
n=sys.argv[3] if len(sys.argv)>3 else '50000'
pattern='^BenchmarkDispatchAudit$/^'+case.replace('/','$/^')+'$'
subprocess.run(['python3','-B','docs/experiments/dispatch-candidates/run.py','measure','--output',str(pair),'--dump',str(Path('.codex/data/production-dump.json').resolve()),'--suite','profile','--label','profile-focused','--iterations',n,'--pattern',pattern],check=True)
lock=open('/private/tmp/ruleix-benchmark.lock','a')
fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
for variant in ['baseline','candidate']:
 for suffix,flags,extension in [('cpu-unfiltered',['-top','-nodecount=30'],'cpu'),('mem-search',['-top','-nodecount=30','-alloc_objects','-focus=searchBatch|searchShortBatch'],'mem')]:
  p=subprocess.run(['go','tool','pprof',*flags,str(pair/(variant+'.test')),str(pair/'profile-focused'/(variant+'.'+extension))],text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,check=True)
  (pair/'profile-focused'/(variant+'-'+suffix+'.txt')).write_text(p.stdout)
print('PROFILES COMPLETE',flush=True)
