import datetime,hashlib,json,os,statistics,subprocess,time
from pathlib import Path
base=Path('/tmp/ruleix-atomic-trial');out=base/'results'/'adaptive-unchanged256-released-5m';out.mkdir(parents=True,exist_ok=False)
metadata=json.loads((base/'metadata.json').read_text())
metadata['versions']={'flat':metadata['versions']['flat'],'adaptiveoffsets':json.loads((base/'adaptiveoffsets-source.json').read_text())}
for name,version in metadata['versions'].items():
 binary=base/(name+'.test');version['binary_sha256']=hashlib.sha256(binary.read_bytes()).hexdigest()
 version['binary_bytes']=binary.stat().st_size
metadata['started_at']=datetime.datetime.now(datetime.timezone.utc).isoformat()
metadata['case']='5000000/256/unchanged/readers';metadata['iterations']=1000;metadata['samples']=3
metadata['orders']=[['flat','adaptiveoffsets'],['adaptiveoffsets','flat'],['flat','adaptiveoffsets']]
env={k:v for k,v in os.environ.items()if not k.startswith('RULEIX_')}
env.update(GOMAXPROCS='4',GOGC='100',RULEIX_RESOURCE_SIZE='5000000',RULEIX_RESOURCE_INTERVAL='25ms',RULEIX_RESOURCE_REQUIRE_PROBE='0',RULEIX_RESOURCE_RELEASE_INPUT='1')
env.pop('GOMEMLIMIT',None)
metadata['benchmark_env']={k:env.get(k)for k in ['GOMAXPROCS','GOGC','GOMEMLIMIT','RULEIX_RESOURCE_SIZE','RULEIX_RESOURCE_INTERVAL','RULEIX_RESOURCE_REQUIRE_PROBE','RULEIX_RESOURCE_RELEASE_INPUT']}
(out/'metadata.json').write_text(json.dumps(metadata,indent=2)+'\n')
records=[]
pattern='^BenchmarkResourceProductionContention$/^5000000$/^256$/^unchanged$/^readers$'
for sample,order in enumerate(metadata['orders']):
 for version in order:
  stem=f'{sample}-{version}';command=[str(base/(version+'.test')),'-test.run=^$','-test.bench='+pattern,'-test.benchtime=1000x','-test.benchmem','-test.count=1']
  print('Starting '+stem,flush=True);started=time.time()
  with (out/(stem+'.txt')).open('w')as log,(out/(stem+'-host.jsonl')).open('w')as host:
   process=subprocess.Popen(command,env=env,stdout=log,stderr=subprocess.STDOUT)
   while process.poll()is None:
    data=subprocess.check_output(['ps','-axo','pid,rss,pcpu,comm'],text=True)
    host.write(json.dumps({'time':time.time(),'ps':data})+'\n');host.flush();time.sleep(2)
  if process.returncode:raise SystemExit(f'{stem} failed {process.returncode}; see its log')
  lines=[line for line in (out/(stem+'.txt')).read_text().splitlines()if line.startswith('BenchmarkResourceProductionContention/')]
  assert len(lines)==1,(stem,lines)
  fields=lines[0].split();assert int(fields[1])==1000,(stem,fields[:2])
  metrics={fields[n+1]:float(fields[n])for n in range(2,len(fields),2)}
  assert metrics.get('busy-search-calls/s',metrics.get('busy-search-searches/s',0))>0 or any('busy-search' in k and '/s' in k for k in metrics),(stem,metrics.keys())
  row={'sample':sample,'version':version,'command':command,'seconds':time.time()-started,'metrics':metrics}
  records.append(row);(out/'samples.jsonl').write_text(''.join(json.dumps(r)+'\n'for r in records))
  summary={}
  for name in metadata['versions']:
   rows=[r['metrics']for r in records if r['version']==name]
   if rows:summary[name]={key:statistics.median(r[key]for r in rows if key in r)for key in set().union(*(r.keys()for r in rows))}
  (out/'summary.json').write_text(json.dumps(summary,indent=2)+'\n')
  selected={k:v for k,v in metrics.items()if k in ['busy-search-p99-us','busy-search-p50-us','busy-search-max-us','upsert-p50-us','updates/s']or('busy-search'in k and '/s'in k)}
  print('Finished '+stem+' '+json.dumps(selected),flush=True)
print('Completed six released-input unchanged256 controls',flush=True)
