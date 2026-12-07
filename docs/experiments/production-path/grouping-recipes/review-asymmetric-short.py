import fcntl,json,subprocess,time
from pathlib import Path
R=Path('/private/tmp/ruleix-production-path');phase='grouping-asymmetric-clean';r=R/phase;pair=r/'pair'
flags=json.loads((r/'after-gates.json').read_text())['primary_flags']
assert len(flags)==1 and flags[0]['benchmark']=='BenchmarkRedundantTypedMiss/Source8/Width5/anchor'
name=flags[0]['benchmark'];pattern='^BenchmarkRedundantTypedMiss$/^Source8$/^Width5$/^anchor$'
(r/'short-precision-declaration.json').write_text(json.dumps({'declared_unix':time.time(),'initial_pooled_flag':flags[0],'initial_iterations':100000,'baseline_ns':101.5,'initial_expected_timed_ms':10.15,'reason':'The global 100000-call cap leaves this 100ns miss case far below the intended 200ms confirmation duration. Run explicit duration controls on identical immutable binaries; retain every original and repeat result. These are focused diagnostic counts, not a default million-request bank. No claim that the source of a difference is code layout without further evidence.','runs':[{'label':'precision-short','iterations':2000000,'expected_baseline_ms':203},{'label':'duration-short','iterations':20000000,'expected_baseline_ms':2030}], 'profile_iterations':20000000},indent=2)+'\n')
for label,n in [('precision-short',2000000),('duration-short',20000000)]:
 subprocess.run(['python3','-u','-B',str(R/'measure.py'),phase,label,str(n),name],check=True)
subprocess.run(['python3','-u','-B',str(R/'run-observed.py'),'measure','--output',str(pair),'--dump',str(Path('.codex/data/production-dump.json').resolve()),'--suite','profile','--label','profile-short-anchor','--iterations','20000000','--pattern',pattern],check=True)
with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
 fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
 for v in ['baseline','candidate']:
  for name,args in [('top',['-top','-nodecount=50']),('short-functions',['-list=searchShortBatch|batchContext|batchPostings|searchBatch'])]:
   p=subprocess.run(['go','tool','pprof',*args,str(pair/(v+'.test')),str(pair/'profile-short-anchor'/(v+'.cpu'))],stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,check=True)
   (pair/'profile-short-anchor'/(v+'-'+name+'.txt')).write_text(p.stdout)
  p=subprocess.run(['go','tool','nm','-size',str(pair/(v+'.test'))],capture_output=True,text=True,check=True)
  (pair/(v+'-short-symbols.txt')).write_text('\n'.join(x for x in p.stdout.splitlines() if '.dict.Index[' in x or 'go.shape.[7]int' in x and any(s in x for s in ['searchShortBatch','batchContext','batchPostings','searchBatch','close']))+'\n')
  p=subprocess.run(['go','tool','objdump','-s',r'go.shape.\[7\]int.*(searchShortBatch|searchBatch|batchContext|close|batchPostings)',str(pair/(v+'.test'))],capture_output=True,text=True,check=True)
  (pair/(v+'-short-asm.txt')).write_text(p.stdout)
print('SHORT PRECISION AND PAIRED PROFILES FINISHED',flush=True)
