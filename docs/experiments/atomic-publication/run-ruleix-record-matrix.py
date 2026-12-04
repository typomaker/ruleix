import datetime,json,os,statistics,subprocess,time
from pathlib import Path
base=Path('/tmp/ruleix-atomic-trial');out=base/'results'/'record-matrix-released-5m';out.mkdir(parents=True,exist_ok=False)
env={k:v for k,v in os.environ.items()if not k.startswith('RULEIX_')};env.update(GOMAXPROCS='4',GOGC='100',RULEIX_RESOURCE_SIZE='5000000',RULEIX_RESOURCE_INTERVAL='25ms',RULEIX_RESOURCE_REQUIRE_PROBE='0',RULEIX_RESOURCE_RELEASE_INPUT='1');env.pop('GOMEMLIMIT',None)
meta={'started_at':datetime.datetime.now(datetime.timezone.utc).isoformat(),'versions':{'flat':'flat-sources.json','recordunique':'recordunique-sources.json'},'env':{k:env.get(k)for k in ['GOMAXPROCS','GOGC','GOMEMLIMIT','RULEIX_RESOURCE_SIZE','RULEIX_RESOURCE_INTERVAL','RULEIX_RESOURCE_REQUIRE_PROBE','RULEIX_RESOURCE_RELEASE_INPUT']},'orders':[['flat','recordunique'],['recordunique','flat'],['flat','recordunique']],'case':'BenchmarkResourceProductionContention/5000000/{1,16,256}/{changed,unchanged,delete-cycle}/{isolated,readers}','benchtime':'100x','note':'Shared fixture per process; all18leaves; input released before leaves; coarse distributions, not extreme-tail certification.'}
(out/'metadata.json').write_text(json.dumps(meta,indent=2)+'\n');records=[]
pattern='^BenchmarkResourceProductionContention$/^5000000$/^(1|16|256)$/^(changed|unchanged|delete-cycle)$/^(isolated|readers)$'
for sample,order in enumerate(meta['orders']):
 for version in order:
  stem=f'{sample}-{version}';cmd=[str(base/(version+'.test')),'-test.run=^$','-test.bench='+pattern,'-test.benchtime=100x','-test.benchmem','-test.count=1'];print('Starting '+stem,flush=True)
  with (out/(stem+'.txt')).open('w')as log,(out/(stem+'-host.jsonl')).open('w')as host:
   p=subprocess.Popen(cmd,env=env,stdout=log,stderr=subprocess.STDOUT)
   while p.poll()is None:
    host.write(json.dumps({'time':time.time(),'ps':subprocess.check_output(['ps','-axo','pid,rss,pcpu,comm'],text=True)})+'\n');host.flush();time.sleep(2)
  if p.returncode:raise SystemExit(p.returncode)
  lines=[line for line in (out/(stem+'.txt')).read_text().splitlines()if line.startswith('BenchmarkResourceProductionContention/')];assert len(lines)==18,(stem,len(lines))
  for line in lines:
   f=line.split();assert int(f[1])==100;metrics={f[n+1]:float(f[n])for n in range(2,len(f),2)}
   records.append({'sample':sample,'version':version,'case':f[0],'command':cmd,'metrics':metrics})
  (out/'samples.jsonl').write_text(''.join(json.dumps(r)+'\n'for r in records));summary={}
  for case in sorted({r['case']for r in records}):
   summary[case]={}
   for name in meta['versions']:
    rows=[r['metrics']for r in records if r['version']==name and r['case']==case]
    if rows:summary[case][name]={k:statistics.median(r[k]for r in rows)for k in rows[0]}
  # The full18-case summary may exceed the repository500-line limit; split when archiving.
  (out/'summary.json').write_text(json.dumps(summary,indent=2)+'\n');print('Finished '+stem,flush=True)
print('Completed six full update-matrix controls',flush=True)
