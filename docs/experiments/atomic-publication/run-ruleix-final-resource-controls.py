import datetime,json,os,subprocess,time
from pathlib import Path
base=Path('/tmp/ruleix-atomic-trial');root=base/'results';records=[]
orders=lambda a,b:[[a,b],[b,a]]
baseenv={k:v for k,v in os.environ.items()if not k.startswith('RULEIX_')};baseenv.update(GOMAXPROCS='4',GOGC='100',RULEIX_RESOURCE_SIZE='5000000');baseenv.pop('GOMEMLIMIT',None)
cases=[
 ('final-input-kept-changed16','^BenchmarkResourceProductionContention$/^5000000$/^16$/^changed$/^readers$','500x',{},orders('flat','finaltrial')),
 ('final-vs-cold-unchanged','^BenchmarkResourceProductionContention$/^5000000$/^256$/^unchanged$/^readers$','250x',{'RULEIX_RESOURCE_RELEASE_INPUT':'1'},orders('coldsource','finaltrial')),
 ('final-search-only','^BenchmarkResourceProductionSearchOnly$/^5000000$/^(default|released)$','1x',{},orders('flat','finaltrial')),
 ('final-search-only-shuffled','^BenchmarkResourceProductionSearchOnly$/^5000000$/^(default|released)$','1x',{'RULEIX_RESOURCE_SHUFFLE':'1'},orders('flat','finaltrial')),
 ('final-retained','^BenchmarkResourceAttachedIndex$/^5000000$/^regular$','1x',{},orders('flat','finaltrial')),
 ('final-refresh-peak','^BenchmarkResourceProductionRefreshPeak$/^5000000$/^(1|16|256)$','1x',{},orders('flat','finaltrial')),
 ('final-maintenance','^(BenchmarkResourceSyncMaintenance|BenchmarkLossyPrecisionMaintenance)$','1x',{},orders('flatfinal','finaltrial')),
 ('final-history-memory','^BenchmarkResourceProductionHistoryMemory$/^5000000$','1x',{},orders('flatfinal','finaltrial')),
 ('final-unique5m','^BenchmarkPublicUniqueSearch$','1s',{'GOMAXPROCS':'1'},orders('flatunique','finaltrial')),
]
for name,pattern,duration,extra,rounds in cases:
 d=root/name;d.mkdir(exist_ok=False);env=dict(baseenv,**extra)
 if 'Contention' in pattern:env.update(RULEIX_RESOURCE_INTERVAL='25ms',RULEIX_RESOURCE_REQUIRE_PROBE='0')
 meta={'started_at':datetime.datetime.now(datetime.timezone.utc).isoformat(),'host':'M1 Max64GB Darwin/arm64','go':'go1.27.3','env':{k:env.get(k)for k in ['GOMAXPROCS','GOGC','GOMEMLIMIT','RULEIX_RESOURCE_SIZE','RULEIX_RESOURCE_RELEASE_INPUT','RULEIX_RESOURCE_SHUFFLE','RULEIX_RESOURCE_INTERVAL']},'pattern':pattern,'benchtime':duration,'orders':rounds,'manifests':{v:v+'-sources.json'for order in rounds for v in order},'note':'Sequential children; no overlapping performance/build/test jobs. Memory diagnostics are not latency claims.'}
 (d/'metadata.json').write_text(json.dumps(meta,indent=2)+'\n')
 for sample,order in enumerate(rounds):
  for v in order:
   stem=f'{sample}-{v}';cmd=[str(base/(v+'.test')),'-test.run=^$','-test.bench='+pattern,'-test.benchtime='+duration,'-test.benchmem','-test.count=1'];print('Starting '+name+'/'+stem,flush=True);started=time.time()
   with (d/(stem+'.txt')).open('w')as log,(d/(stem+'-host.jsonl')).open('w')as host:
    p=subprocess.Popen(cmd,env=env,stdout=log,stderr=subprocess.STDOUT)
    while p.poll()is None:
     host.write(json.dumps({'time':time.time(),'ps':subprocess.check_output(['ps','-axo','pid,rss,pcpu,comm'],text=True)})+'\n');host.flush();time.sleep(2)
   if p.returncode:raise SystemExit(f'FAILED {name}/{stem}, returncode={p.returncode}; see raw log')
   lines=[l for l in (d/(stem+'.txt')).read_text().splitlines()if l.startswith('Benchmark')]
   if not lines:raise SystemExit('No benchmark leaves: '+name+'/'+stem)
   for line in lines:
    a=line.split();records.append({'control':name,'sample':sample,'version':v,'case':a[0],'iterations':int(a[1]),'command':cmd,'metrics':{a[n+1]:float(a[n])for n in range(2,len(a),2)}})
   (d/'samples.jsonl').write_text(''.join(json.dumps(r)+'\n'for r in records if r['control']==name))
   print('Finished '+name+'/'+stem+' in '+str(round(time.time()-started,1))+'s',flush=True)
print('Completed all final resource controls',flush=True)
