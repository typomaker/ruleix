import fcntl,subprocess,sys
from pathlib import Path
root=Path(sys.argv[1]).resolve();pair=root/'pair'
case=sys.argv[2] if len(sys.argv)>2 else 'source-64/100'
n=sys.argv[3] if len(sys.argv)>3 else '50000'
label=sys.argv[4] if len(sys.argv)>4 else 'profile-focused'
pattern=('^'+case.replace('/','$/^')+'$') if case.startswith('Benchmark') else '^BenchmarkDispatchAudit$/^'+case.replace('/','$/^')+'$'
subprocess.run(['python3','-B','docs/experiments/dispatch-candidates/run.py','measure','--output',str(pair),'--dump',str(Path('.codex/data/production-dump.json').resolve()),'--suite','profile','--label',label,'--iterations',n,'--pattern',pattern],check=True)
lock=open('/private/tmp/ruleix-benchmark.lock','a')
fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
for variant in ['baseline','candidate']:
 for suffix,flags,extension in [('cpu-unfiltered',['-top','-nodecount=30'],'cpu'),('mem-unfiltered',['-top','-nodecount=30','-alloc_objects'],'mem'),('mem-search',['-top','-nodecount=30','-alloc_objects','-focus=Search|search|prepareNative|buildCapturedNativeQuery'],'mem')]:
  p=subprocess.run(['go','tool','pprof',*flags,str(pair/(variant+'.test')),str(pair/label/(variant+'.'+extension))],text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,check=True)
  (pair/label/(variant+'-'+suffix+'.txt')).write_text(p.stdout)
print('PROFILES COMPLETE',flush=True)
