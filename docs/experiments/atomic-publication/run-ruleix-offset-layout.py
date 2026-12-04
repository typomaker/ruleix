import datetime,hashlib,json,os,statistics,subprocess,time
from pathlib import Path
base=Path('/tmp/ruleix-atomic-trial');out=base/'results'/'offset-layout';out.mkdir(parents=True,exist_ok=False)
env={k:v for k,v in os.environ.items()if not k.startswith('RULEIX_')};env.update(GOMAXPROCS='4',GOGC='100');env.pop('GOMEMLIMIT',None)
meta={'started_at':datetime.datetime.now(datetime.timezone.utc).isoformat(),'versions':{'offsetpointer':str(base/'offsetpointer-source.json'),'offsetlayout':str(base/'offsetlayout-source.json')},'env':{'GOMAXPROCS':'4','GOGC':'100','GOMEMLIMIT':None},'benchtime':'1s','samples':3,'orders':[['offsetpointer','offsetlayout'],['offsetlayout','offsetpointer'],['offsetpointer','offsetlayout']]}
(out/'metadata.json').write_text(json.dumps(meta,indent=2)+'\n');records=[]
for sample,order in enumerate(meta['orders']):
 for version in order:
  stem=f'{sample}-{version}';cmd=[str(base/(version+'.test')),'-test.run=^$','-test.bench=^BenchmarkPersistentOffsetsLookup$','-test.benchtime=1s','-test.benchmem','-test.count=1']
  print('Starting '+stem,flush=True)
  with (out/(stem+'.txt')).open('w')as log:
   p=subprocess.run(cmd,env=env,stdout=log,stderr=subprocess.STDOUT)
  if p.returncode:raise SystemExit(p.returncode)
  lines=[line for line in (out/(stem+'.txt')).read_text().splitlines()if line.startswith('BenchmarkPersistentOffsetsLookup/')];assert len(lines)==8,(stem,len(lines))
  for line in lines:
   f=line.split();records.append({'sample':sample,'version':version,'case':f[0],'iterations':int(f[1]),'command':cmd,'metrics':{f[n+1]:float(f[n])for n in range(2,len(f),2)}})
  (out/'samples.jsonl').write_text(''.join(json.dumps(r)+'\n'for r in records))
  summary={}
  for case in sorted({r['case']for r in records}):
   summary[case]={}
   for name in meta['versions']:
    rows=[r['metrics']for r in records if r['case']==case and r['version']==name]
    if rows:summary[case][name]={k:statistics.median(r[k]for r in rows)for k in rows[0]}
  (out/'summary.json').write_text(json.dumps(summary,indent=2)+'\n');print('Finished '+stem,flush=True)
print('Completed six interleaved component controls',flush=True)
