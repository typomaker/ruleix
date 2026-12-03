import subprocess,os,json,time
from pathlib import Path
root=Path('/Users/albertsultanov/Project/ruleix');base=Path('/tmp/ruleix-dirty-equality');out=base/'profiles';out.mkdir(exist_ok=True)
records=[]
for n,version in enumerate(['before','after','after','before']):
 directory=out/(str(n)+'-'+version);directory.mkdir(exist_ok=True)
 binary=base/('profile-'+version)/'trace.test'
 command=[str(binary),'-test.run=^$','-test.bench=^BenchmarkResourceProductionContention$/^5000000$/^16$/^changed$/^readers$','-test.benchtime=1000x','-test.count=1','-test.benchmem','-test.memprofilerate=16384']
 env=dict(os.environ,GOMAXPROCS='4',RULEIX_RESOURCE_SIZE='5000000',RULEIX_RESOURCE_INTERVAL='25ms',RULEIX_SEARCH_DELAY_TRACE=str(directory))
 print('Profiling',n,version,flush=True)
 with (directory/'benchmark.txt').open('w')as log:
  process=subprocess.Popen(command,cwd=root,env=env,stdout=log,stderr=subprocess.STDOUT)
  with (directory/'host.jsonl').open('w')as host:
   while process.poll()is None:
    host.write(json.dumps({'time':time.time(),'ps':subprocess.check_output(['ps','-axo','pid,pcpu,comm'],text=True)})+'\n');host.flush();time.sleep(2)
 if process.returncode:raise SystemExit(process.returncode)
 assert any(line.startswith('BenchmarkResourceProductionContention/5000000/16/changed/readers-')for line in (directory/'benchmark.txt').read_text().splitlines())
 records.append({'version':version,'command':command,'output':str(directory)})
 (out/'runs.json').write_text(json.dumps(records,indent=2)+'\n')
for row in records:
 directory=Path(row['output']);binary=base/('profile-'+row['version'])/'trace.test'
 subprocess.run(['python3','docs/experiments/resource-updates/search-delay/analyze.py',str(directory/'trace.out')],cwd=root,check=True)
 for name,args in [('cpu',['-top']),('writer-cpu',['-top','-tagfocus=ruleix.writer=publish.*']),('alloc-delta',['-top','-sample_index=alloc_space','-base='+str(directory/'alloc-before.pprof')])]:
  profile=directory/('alloc-after.pprof'if name=='alloc-delta'else'cpu.pprof')
  with (directory/(name+'.txt')).open('w')as file:subprocess.run(['go','tool','pprof',*args,str(binary),str(profile)],cwd=root,stdout=file,check=True)
 print('Analyzed',directory.name,flush=True)
