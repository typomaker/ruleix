import os,subprocess,pathlib,json,hashlib
base=pathlib.Path('/tmp/ruleix-atomic-trial');out=base/'results'/'record-mode-profiles';out.mkdir(exist_ok=False)
env={k:v for k,v in os.environ.items()if not k.startswith('RULEIX_')};env.update(GOMAXPROCS='1',GOGC='100');env.pop('GOMEMLIMIT',None)
rows=[]
for case in ['composite/100','lossy/16']:
 for i,v in enumerate(['flat','recordunique','recordunique','flat']):
  stem=out/f'{case.replace("/","-")}-{i}-{v}';cmd=[str(base/(v+'.test')),'-test.run=^$','-test.bench=^BenchmarkSyncPublicSearch$/^'+case.split('/')[0]+'$/^'+case.split('/')[1]+'$','-test.benchtime=5s','-test.benchmem','-test.cpuprofile='+str(stem)+'.cpu','-test.memprofile='+str(stem)+'.alloc','-test.memprofilerate=16384']
  print('Starting '+stem.name,flush=True)
  with open(str(stem)+'.txt','w')as f:subprocess.run(cmd,env=env,stdout=f,stderr=subprocess.STDOUT,check=True)
  rows.append(dict(stem=stem.name,command=cmd,binary_sha256=hashlib.sha256((base/(v+'.test')).read_bytes()).hexdigest()));print('Finished '+stem.name,flush=True)
(out/'metadata.json').write_text(json.dumps(dict(env={'GOMAXPROCS':'1','GOGC':'100','GOMEMLIMIT':None},runs=rows),indent=2)+'\n')
for row in rows:
 stem=out/row['stem']
 for mode in ['cpu','alloc_space']:
  cmd=['go','tool','pprof','-top','-nodecount=50','-focus=searchBatch']
  if mode!='cpu':cmd+=['-sample_index='+mode]
  with open(str(stem)+'-'+mode+'.txt','w')as f:subprocess.run(cmd+[str(stem)+('.cpu'if mode=='cpu'else'.alloc')],stdout=f,stderr=subprocess.STDOUT,check=True)
print('Completed both mode profiles',flush=True)
