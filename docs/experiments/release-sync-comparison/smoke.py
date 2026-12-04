import os,pathlib,subprocess,re,json
root=pathlib.Path(__file__).resolve().parent;base=pathlib.Path('/tmp/ruleix-release-sync-compare');out=root/'smoke';out.mkdir(exist_ok=True)
env={k:v for k,v in os.environ.items()if not k.startswith('RULEIX_')};env.update(GOMAXPROCS='4',GOGC='100',RULEIX_COMPARE_SIZE='38098');env.pop('GOMEMLIMIT',None)
digests={};records=[]
for retired in [0,60]:
 for readers in [0,1]:
  for memory in [0,1]:
   for method,version in [('rebuild','release'),('sync','current'),('cycle','current')]:
    stem=f'{retired}-{readers}-{memory}-{method}';print(stem,flush=True)
    current=dict(env,RULEIX_COMPARE_RETIRED=str(retired),RULEIX_COMPARE_READERS=str(readers),RULEIX_COMPARE_MEMORY=str(memory),RULEIX_COMPARE_METHOD=method)
    cmd=[str(base/(version+'.test')),'-test.run=^$','-test.bench=^BenchmarkReleaseSyncComparison$','-test.benchtime=1x','-test.benchmem','-test.v']
    r=subprocess.run(cmd,env=current,capture_output=True,text=True);(out/(stem+'.txt')).write_text(r.stdout+r.stderr);assert r.returncode==0,(stem,r.stdout,r.stderr)
    match=re.search(r'initial-digest=([a-f0-9]+) final-digest=([a-f0-9]+)',r.stdout);assert match,stem
    digest=match.groups()
    if retired in digests:assert digest==digests[retired],(stem,digest,digests[retired])
    digests[retired]=digest;records.append({'case':stem,'command':cmd,'digest':digest,'passed':True})
(out/'validation.json').write_text(json.dumps({'size':38098,'cases':records},indent=2)+'\n')
print('All24 smoke transitions and cross-version digests pass',flush=True)
