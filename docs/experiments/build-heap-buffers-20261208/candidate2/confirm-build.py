import fcntl,json,statistics
from pathlib import Path
R=Path('/private/tmp/ruleix-build-heap-experiments-20261208/candidate2');s=(R/'driver.py').read_text();ns={'__name__':'build_confirmation'};exec(compile(s[:s.index('from types import SimpleNamespace')],str(R/'driver.py'),'exec'),ns);r=ns['runner'];pair=R/'pair';r.verify_prepared(pair);d=R/'latency-confirmation';d.mkdir();records=[];env=r.environment(ns['REPO']/'.codex/data/production-dump.json')
initial=json.loads((R/'latency/results.json').read_text());modes=[]
for m in ['cold','warm-rebuild','clean-rebuild']:
 a=statistics.median(x['measured']['latency_ns'] for x in initial if x['scenario']==m and x['variant']=='baseline');b=statistics.median(x['measured']['latency_ns'] for x in initial if x['scenario']==m and x['variant']=='candidate')
 if b/a>1.01:modes.append(m)
(d/'selection.json').write_text(json.dumps({'criterion':'All initial Build latency median increases above1%; one independent series, no sample pooling','modes':modes})+'\n')
(d/'results.json').write_text('[]\n')
with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
 fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
 for mode in modes:
  for i,v in enumerate(r.ORDER):
   label=mode+'-'+str(i)+'-'+v;cmd=[str(pair/(v+'.test')),'-test.run=^TestLifecycleLatencySnapshot$','-test.v','-test.count=1'];run=r.public.run(cmd,d/(label+'.txt'),dict(env,RULEIX_LATENCY_SCENARIO=mode));payload=[l.split('LIFECYCLE_LATENCY_JSON=',1)[1] for l in (d/(label+'.txt')).read_text().splitlines() if 'LIFECYCLE_LATENCY_JSON=' in l];assert len(payload)==1;records.append({'label':label,'variant':v,'scenario':mode,'run':run,'measured':json.loads(payload[0])});(d/'results.json').write_text(json.dumps(records)+'\n')
print('Independent Build confirmation complete',flush=True)
