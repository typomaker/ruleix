import subprocess,os,json
from pathlib import Path
base=Path('/tmp/ruleix-atomic-trial');d=base/'results/batchfilter-profiles';d.mkdir(exist_ok=False)
env=dict(os.environ,GOMAXPROCS='1',GOGC='100');env.pop('GOMEMLIMIT',None)
for i,v in enumerate(['flatids','batchfilter','batchfilter','flatids']):
 p=d/f'{i}-{v}';cmd=[str(base/(v+'.test')),'-test.run=^$','-test.bench=^BenchmarkSyncPublicSearch$/^composite$/^100$','-test.benchtime=300x','-test.benchmem','-test.cpuprofile='+str(p)+'.cpu','-test.memprofile='+str(p)+'.mem','-test.memprofilerate=1']
 print(str(p),flush=True);r=subprocess.run(cmd,env=env,capture_output=True,text=True);p.with_suffix('.txt').write_text(r.stdout+r.stderr);assert r.returncode==0
(d/'metadata.json').write_text(json.dumps({'order':['flatids','batchfilter','batchfilter','flatids'],'iterations':300,'env':{'GOMAXPROCS':'1','GOGC':'100'},'profiles':'CPU and rate1 alloc_space; same exact leaf'},indent=2))
for i,v in enumerate(['flatids','batchfilter','batchfilter','flatids']):
 p=d/f'{i}-{v}'
 for ext,args in [('cpu',[]),('mem',['-alloc_space'])]:
  r=subprocess.run(['go','tool','pprof','-top','-nodecount=40']+args+[str(base/(v+'.test')),str(p)+'.'+ext],capture_output=True,text=True);(d/f'{i}-{v}-{ext}-top.txt').write_text(r.stdout+r.stderr)
print('Done',flush=True)
