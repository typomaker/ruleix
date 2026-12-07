import fcntl,subprocess,json
from pathlib import Path
r=Path('/private/tmp/ruleix-production-path/eq-prefix/pair');out=r/'profile-late';out.mkdir()
commands=[]
with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
 fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
 for v in ['baseline','candidate']:
  cmd=[str(r/(v+'.test')),'-test.run=^$','-test.bench=^BenchmarkRedundantMiss$/^Source64$/^Width100$/^later$','-test.benchtime=500000x','-test.cpu=1','-test.benchmem','-test.cpuprofile='+str(out/(v+'.cpu')),'-test.memprofile='+str(out/(v+'.mem'))]
  with open(out/(v+'-run.txt'),'w') as stream:subprocess.run(cmd,stdout=stream,stderr=subprocess.STDOUT,check=True)
  commands.append(cmd)
  for label,args in [('top',['-top','-nodecount=40']),('eq',['-list=applyBatchMasks']),('prefix',['-list=applyEqualityPrefix'])]:
   p=subprocess.run(['go','tool','pprof',*args,str(r/(v+'.test')),str(out/(v+'.cpu'))],text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
   (out/(v+'-'+label+'.txt')).write_text(p.stdout)
  p=subprocess.run(['go','tool','objdump','-s','applyBatchMasks$',str(r/(v+'.test'))],text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,check=True)
  (out/(v+'-frames.txt')).write_text('\n'.join(x for x in p.stdout.splitlines() if x.startswith('TEXT ') or 'SUB $' in x)+'\n')
 (out/'commands.json').write_text(json.dumps(commands,indent=2)+'\n')
