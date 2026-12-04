import datetime,json,os,statistics,subprocess,time
from pathlib import Path
base=Path('/tmp/ruleix-atomic-trial');out=base/'results'/'adaptive-retained-5m';out.mkdir(parents=True,exist_ok=False)
env={k:v for k,v in os.environ.items()if not k.startswith('RULEIX_')};env.update(GOMAXPROCS='4',GOGC='100',RULEIX_RESOURCE_SIZE='5000000');env.pop('GOMEMLIMIT',None)
meta={'started_at':datetime.datetime.now(datetime.timezone.utc).isoformat(),'versions':{'flat':'flat-sources.json','adaptiveoffsets':'adaptiveoffsets-sources.json'},'env':{'GOMAXPROCS':'4','GOGC':'100','GOMEMLIMIT':None,'RULEIX_RESOURCE_SIZE':'5000000'},'orders':[['flat','adaptiveoffsets'],['adaptiveoffsets','flat'],['flat','adaptiveoffsets']],'case':'BenchmarkResourceAttachedIndex/5000000/regular','benchtime':'1x','note':'Input-kept heap delta; page census after heap sample. RSS monitoring includes construction/input.'}
(out/'metadata.json').write_text(json.dumps(meta,indent=2)+'\n');records=[]
for sample,order in enumerate(meta['orders']):
 for version in order:
  stem=f'{sample}-{version}';cmd=[str(base/(version+'.test')),'-test.run=^$','-test.bench=^BenchmarkResourceAttachedIndex$/^5000000$/^regular$','-test.benchtime=1x','-test.benchmem','-test.count=1'];print('Starting '+stem,flush=True)
  with (out/(stem+'.txt')).open('w')as log,(out/(stem+'-host.jsonl')).open('w')as host:
   p=subprocess.Popen(cmd,env=env,stdout=log,stderr=subprocess.STDOUT)
   while p.poll()is None:
    host.write(json.dumps({'time':time.time(),'ps':subprocess.check_output(['ps','-axo','pid,rss,pcpu,comm'],text=True)})+'\n');host.flush();time.sleep(1)
  if p.returncode:raise SystemExit(p.returncode)
  lines=[line for line in (out/(stem+'.txt')).read_text().splitlines()if line.startswith('BenchmarkResourceAttachedIndex/')];assert len(lines)==1
  f=lines[0].split();assert int(f[1])==1;metrics={f[n+1]:float(f[n])for n in range(2,len(f),2)}
  records.append({'sample':sample,'version':version,'command':cmd,'metrics':metrics});(out/'samples.jsonl').write_text(''.join(json.dumps(r)+'\n'for r in records))
  summary={}
  for name in meta['versions']:
   rows=[r['metrics']for r in records if r['version']==name]
   if rows:summary[name]={k:statistics.median(r[k]for r in rows)for k in rows[0]}
  (out/'summary.json').write_text(json.dumps(summary,indent=2)+'\n');print('Finished '+stem+' retained '+str(metrics.get('retained-index-B')),flush=True)
print('Completed six retained-index controls',flush=True)
