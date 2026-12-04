import datetime,json,os,statistics,subprocess,time
from pathlib import Path
base=Path('/tmp/ruleix-atomic-trial');out=base/'results'/'public-unique-1m';out.mkdir(parents=True,exist_ok=False)
metadata=json.loads((base/'results'/'public-three-way-patch16'/'metadata.json').read_text())
metadata['started_at']=datetime.datetime.now(datetime.timezone.utc).isoformat();metadata['versions']={name:{'manifest':str(base/(name+'-source.json'))}for name in ['flatunique','checkpointunique','offsetsmall']};metadata['benchmark']='BenchmarkPublicUniqueSearch';metadata['benchtime']='1s';metadata['samples']=3;metadata['orders']=[['flatunique','checkpointunique','offsetsmall'],['offsetsmall','flatunique','checkpointunique'],['checkpointunique','offsetsmall','flatunique']]
env={k:v for k,v in os.environ.items()if not k.startswith('RULEIX_')};env.update(GOMAXPROCS='1',GOGC='100',RULEIX_RESOURCE_SIZE='1000000');env.pop('GOMEMLIMIT',None)
metadata['benchmark_env']={'GOMAXPROCS':'1','GOGC':'100','GOMEMLIMIT':None,'RULEIX_RESOURCE_SIZE':'1000000'}
(out/'metadata.json').write_text(json.dumps(metadata,indent=2)+'\n');records=[]
for sample,order in enumerate(metadata['orders']):
 for version in order:
  stem=f'{sample}-{version}';cmd=[str(base/(version+'.test')),'-test.run=^$','-test.bench=^BenchmarkPublicUniqueSearch$','-test.benchtime=1s','-test.benchmem','-test.count=1']
  print('Starting '+stem,flush=True)
  with (out/(stem+'.txt')).open('w')as log,(out/(stem+'-host.jsonl')).open('w')as host:
   p=subprocess.Popen(cmd,env=env,stdout=log,stderr=subprocess.STDOUT)
   while p.poll()is None:
    host.write(json.dumps({'time':time.time(),'ps':subprocess.check_output(['ps','-axo','pid,pcpu,comm'],text=True)})+'\n');host.flush();time.sleep(2)
  assert p.returncode==0,(stem,p.returncode)
  lines=[line for line in (out/(stem+'.txt')).read_text().splitlines()if line.startswith('BenchmarkPublicUniqueSearch/')]
  assert len(lines)==4,(stem,len(lines))
  for line in lines:
   f=line.split();records.append({'sample':sample,'version':version,'case':f[0],'iterations':int(f[1]),'metrics':{f[n+1]:float(f[n])for n in range(2,len(f),2)}})
  (out/'samples.jsonl').write_text(''.join(json.dumps(r)+'\n'for r in records))
  summary={}
  for case in sorted(set(r['case']for r in records)):
   summary[case]={}
   for name in ['flatunique','checkpointunique','offsetsmall']:
    rows=[r['metrics']for r in records if r['case']==case and r['version']==name]
    if rows:summary[case][name]={k:statistics.median(r[k]for r in rows)for k in rows[0]}
  (out/'summary.json').write_text(json.dumps(summary,indent=2)+'\n');print('Finished '+stem,flush=True)
print('Completed all nine public API mode controls',flush=True)
