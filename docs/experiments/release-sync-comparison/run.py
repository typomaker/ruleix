import datetime,hashlib,json,os,pathlib,re,statistics,subprocess,time
root=pathlib.Path(__file__).resolve().parent;base=pathlib.Path('/tmp/ruleix-release-sync-compare');out=root/'results';out.mkdir(exist_ok=True)
env={k:v for k,v in os.environ.items()if not k.startswith('RULEIX_')};env.update(GOMAXPROCS='4',GOGC='100',RULEIX_COMPARE_SIZE='5000000');env.pop('GOMEMLIMIT',None)
controls=[(retired,readers,memory)for retired in [60,0]for readers in [0,1]for memory in [0,1]]
orders=[[('rebuild','release'),('sync','current'),('cycle','current')],[('cycle','current'),('sync','current'),('rebuild','release')]]
meta={'started_at':datetime.datetime.now(datetime.timezone.utc).isoformat(),'host':'M1 Max64GB Darwin/arm64','go':'go1.27.3','size':5000000,'feed_batch':4096,'orders':orders,'controls':controls,'env':{'GOMAXPROCS':'4','GOGC':'100','GOMEMLIMIT':None},'sampling':'250us memory-only; normal latency measured separately','revisions':{'release':'a859f9d15e8ff98575d0e7ae4bb2c77fb46491c4','current':'c665d9c66eeb56e879e5886d837554dc611fba19'},'note':'Sequential children; no other benchmark/build/test/lint/profile job overlaps. Old release Index retained until swap, Builder warm. Current sync excludes separately recorded public feed; cycle includes feed.'}
(out/'metadata.json').write_text(json.dumps(meta,indent=2)+'\n');records=[];digests={}
for sample,order in enumerate(orders):
 for retired,readers,memory in (controls if sample==0 else controls[::-1]):
  for method,version in order:
   stem=f'{sample}-{retired}-{readers}-{memory}-{method}';path=out/(stem+'.txt')
   current=dict(env,RULEIX_COMPARE_RETIRED=str(retired),RULEIX_COMPARE_READERS=str(readers),RULEIX_COMPARE_MEMORY=str(memory),RULEIX_COMPARE_METHOD=method)
   cmd=[str(base/(version+'.test')),'-test.run=^$','-test.bench=^BenchmarkReleaseSyncComparison$','-test.benchtime=1x','-test.benchmem','-test.v','-test.timeout=30m']
   print('Starting '+stem,flush=True);started=time.time()
   with path.open('w')as log,(base/(stem+'-host.jsonl')).open('w')as host:
    p=subprocess.Popen(cmd,env=current,stdout=log,stderr=subprocess.STDOUT)
    while p.poll()is None:
     host.write(json.dumps({'time':time.time(),'ps':subprocess.check_output(['ps','-axo','pid,pcpu,rss,comm'],text=True)})+'\n');host.flush();time.sleep(2)
   if p.returncode:raise SystemExit(f'FAILED {stem}: {p.returncode}; see {path}')
   raw=path.read_text();digest=re.search(r'initial-digest=([a-f0-9]+) final-digest=([a-f0-9]+)',raw);assert digest,stem
   if retired in digests:assert digest.groups()==digests[retired],(stem,'digest mismatch')
   digests[retired]=digest.groups()
   line=next(l for l in raw.splitlines()if re.match(r'^BenchmarkReleaseSyncComparison-\d+\s+1\s',l));a=line.split();metrics={a[n+1]:float(a[n])for n in range(2,len(a),2)}
   records.append({'sample':sample,'retired_percent':retired,'readers':readers,'memory_sampling':memory,'method':method,'version':version,'command':cmd,'digest':digest.groups(),'metrics':metrics})
   (out/'samples.jsonl').write_text(''.join(json.dumps(r)+'\n'for r in records))
   summaries=out/'summary';summaries.mkdir(exist_ok=True)
   for retired0,readers0,memory0 in controls:
    entry={'retired_percent':retired0,'readers':readers0,'memory_sampling':memory0,'methods':{}}
    for m in ['rebuild','sync','cycle']:
     rows=[r['metrics']for r in records if r['retired_percent']==retired0 and r['readers']==readers0 and r['memory_sampling']==memory0 and r['method']==m]
     if rows:entry['methods'][m]={'samples':len(rows),'metrics':{k:statistics.median(r[k]for r in rows)for k in rows[0]}}
    if entry['methods']:(summaries/f'{retired0}-{readers0}-{memory0}.json').write_text(json.dumps(entry,indent=2)+'\n')
   print('Finished '+stem+f' in {time.time()-started:.1f}s; operation={metrics["operation-us"]/1e6:.3f}s',flush=True)
print('All48 production transitions and cross-version digests pass',flush=True)
