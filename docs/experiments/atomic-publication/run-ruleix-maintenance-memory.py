import os,subprocess,json,time
from pathlib import Path
base=Path('/tmp/ruleix-atomic-trial');d=base/'results/final-maintenance-memory';d.mkdir(exist_ok=False)
env={k:v for k,v in os.environ.items()if not k.startswith('RULEIX_')};env.update(GOMAXPROCS='4',GOGC='100',RULEIX_RESOURCE_SIZE='5000000',RULEIX_MAINTENANCE_MEMORY='1');env.pop('GOMEMLIMIT',None)
orders=[['flatmemory','finalmemory'],['finalmemory','flatmemory']]
patterns=['^BenchmarkResourceSyncMaintenance$/^5000000$/^compaction$/^(isolated|readers)$','^BenchmarkLossyPrecisionMaintenance$/^(isolated|readers)$']
(d/'metadata.json').write_text(json.dumps({'orders':orders,'patterns':patterns,'env':{'GOMAXPROCS':'4','GOGC':'100','RULEIX_RESOURCE_SIZE':'5000000','RULEIX_MAINTENANCE_MEMORY':'1'},'note':'Memory-only sampling/forced-GC controls; do not use their Search/operation times as ordinary latency measurements. Same benchmark-only overlays over each runtime.'},indent=2))
rows=[]
for sample,order in enumerate(orders):
 for version in order:
  for n,pattern in enumerate(patterns):
   stem=f'{sample}-{version}-{n}';cmd=[str(base/(version+'.test')),'-test.run=^$','-test.bench='+pattern,'-test.benchtime=1x','-test.benchmem'];print('Starting '+stem,flush=True)
   r=subprocess.run(cmd,env=env,capture_output=True,text=True);(d/(stem+'.txt')).write_text(r.stdout+r.stderr);assert r.returncode==0,(stem,r.stdout,r.stderr)
   lines=[l for l in r.stdout.splitlines()if l.startswith('Benchmark')];assert len(lines)==2
   for l in lines:
    a=l.split();rows.append({'sample':sample,'version':version,'case':a[0],'command':cmd,'metrics':{a[n+1]:float(a[n])for n in range(2,len(a),2)}})
   (d/'samples.jsonl').write_text(''.join(json.dumps(r)+'\n'for r in rows));print('Finished '+stem,flush=True)
print('Completed separate maintenance memory controls',flush=True)
