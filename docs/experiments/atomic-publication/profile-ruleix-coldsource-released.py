import os,subprocess,pathlib,json,hashlib,time
base=pathlib.Path('/tmp/ruleix-atomic-trial');out=base/'results'/'coldsource-released-profiles';out.mkdir(exist_ok=False)
env={k:v for k,v in os.environ.items()if not k.startswith('RULEIX_')};env.update(GOMAXPROCS='4',GOGC='100',RULEIX_RESOURCE_SIZE='5000000',RULEIX_RESOURCE_INTERVAL='25ms',RULEIX_RESOURCE_RELEASE_INPUT='1');env.pop('GOMEMLIMIT',None)
rows=[]
for i,v in enumerate(['adaptiveoffsets','coldsource','coldsource','adaptiveoffsets']):
 stem=out/f'{i}-{v}';cmd=[str(base/(v+'.test')),'-test.run=^$','-test.bench=^BenchmarkResourceProductionContention$/^5000000$/^256$/^unchanged$/^readers$','-test.benchtime=1000x','-test.benchmem','-test.cpuprofile='+str(stem)+'.cpu','-test.memprofile='+str(stem)+'.alloc','-test.memprofilerate=16384']
 print('Starting '+stem.name,flush=True)
 with open(str(stem)+'.txt','w')as f: subprocess.run(cmd,env=env,stdout=f,stderr=subprocess.STDOUT,check=True)
 rows.append(dict(version=v,command=cmd,binary_sha256=hashlib.sha256((base/(v+'.test')).read_bytes()).hexdigest()));print('Finished '+stem.name,flush=True)
(out/'metadata.json').write_text(json.dumps(dict(env={k:env.get(k)for k in ['GOMAXPROCS','GOGC','GOMEMLIMIT','RULEIX_RESOURCE_SIZE','RULEIX_RESOURCE_INTERVAL','RULEIX_RESOURCE_RELEASE_INPUT']},runs=rows),indent=2)+'\n')
for i,v in enumerate(['adaptiveoffsets','coldsource','coldsource','adaptiveoffsets']):
 stem=out/f'{i}-{v}'
 for mode in ['cpu','alloc_space']:
  for focus in ['searchBatch','runResourceProductionUpdates','gcBgMarkWorker|gcAssistAlloc']:
   cmd=['go','tool','pprof','-top','-nodecount=45','-focus='+focus]
   if mode!='cpu':cmd+=['-sample_index='+mode]
   cmd+=[str(stem)+('.cpu'if mode=='cpu'else'.alloc')]
   with open(str(stem)+'-'+mode+'-'+focus.replace('|','_')+'.txt','w')as f:subprocess.run(cmd,stdout=f,stderr=subprocess.STDOUT,check=True)
print('Completed ABBA profiles',flush=True)
