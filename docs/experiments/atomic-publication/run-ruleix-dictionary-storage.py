import pathlib,os,subprocess,json,hashlib,statistics
base=pathlib.Path('/tmp/ruleix-atomic-trial');out=base/'results'/'adaptive-dictionary-storage';out.mkdir(exist_ok=False)
env={k:v for k,v in os.environ.items()if not k.startswith('RULEIX_')};env.update(GOMAXPROCS='4',GOGC='100');env.pop('GOMEMLIMIT',None)
rows=[];binary=base/'adaptiveoffsets.test'
(out/'metadata.json').write_text(json.dumps(dict(source_manifest='adaptiveoffsets-sources.json',binary_sha256=hashlib.sha256(binary.read_bytes()).hexdigest(),go='go1.27.3 darwin/arm64',host='M1 Max 64GB',env={'GOMAXPROCS':'4','GOGC':'100','GOMEMLIMIT':None},samples=3,keys=5000000,note='Exact leaves interleaved within each key type; one construction, two forced GCs before retained delta. Census is after the heap sample.'),indent=2)+'\n')
for sample in range(3):
 for key in ['uint64','uuid']:
  for mode in (['native','paged']if sample%2==0 else['paged','native']):
   stem=f'{sample}-{key}-{mode}';cmd=[str(binary),'-test.run=^$','-test.bench=^BenchmarkPersistentOffsetsStorage$/^'+key+'$/^'+mode+'$','-test.benchtime=1x','-test.benchmem']
   print('Starting '+stem,flush=True)
   with (out/(stem+'.txt')).open('w')as f:subprocess.run(cmd,env=env,stdout=f,stderr=subprocess.STDOUT,check=True)
   line=next(l for l in (out/(stem+'.txt')).read_text().splitlines()if l.startswith('BenchmarkPersistentOffsetsStorage/'));p=line.split();m={p[n+1]:float(p[n])for n in range(2,len(p),2)};rows.append(dict(sample=sample,key=key,mode=mode,command=cmd,metrics=m));(out/'samples.jsonl').write_text(''.join(json.dumps(r)+'\n'for r in rows));print('Finished '+stem+' retained '+str(m.get('retained-map-B')),flush=True)
summary={}
for key in ['uint64','uuid']:
 summary[key]={}
 for mode in ['native','paged']:
  group=[r['metrics']for r in rows if r['key']==key and r['mode']==mode];summary[key][mode]={k:statistics.median(r[k]for r in group)for k in group[0]}
(out/'summary.json').write_text(json.dumps(summary,indent=2)+'\n');print('Completed all12 dictionary storage controls',flush=True)
