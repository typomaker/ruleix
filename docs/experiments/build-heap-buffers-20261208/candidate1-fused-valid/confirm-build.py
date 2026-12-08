import fcntl,json
from pathlib import Path
R=Path('/private/tmp/ruleix-build-heap-experiments-20261208/candidate1-fused-valid');s=(R/'driver.py').read_text();ns={'__name__':'build_confirmation'};exec(compile(s[:s.index('from types import SimpleNamespace')],str(R/'driver.py'),'exec'),ns);r=ns['runner'];pair=R/'pair';r.verify_prepared(pair);d=R/'latency-confirmation';d.mkdir();records=[];env=r.environment(ns['REPO']/'.codex/data/production-dump.json')
with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
 fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
 for mode in ['warm-rebuild','clean-rebuild']:
  for i,v in enumerate(r.ORDER):
   label=mode+'-'+str(i)+'-'+v;cmd=[str(pair/(v+'.test')),'-test.run=^TestLifecycleLatencySnapshot$','-test.v','-test.count=1'];run=r.public.run(cmd,d/(label+'.txt'),dict(env,RULEIX_LATENCY_SCENARIO=mode));payload=[l.split('LIFECYCLE_LATENCY_JSON=',1)[1] for l in (d/(label+'.txt')).read_text().splitlines() if 'LIFECYCLE_LATENCY_JSON=' in l];assert len(payload)==1;records.append({'label':label,'variant':v,'scenario':mode,'run':run,'measured':json.loads(payload[0])});(d/'results.json').write_text(json.dumps(records)+'\n')
print('Independent Build confirmation complete',flush=True)
