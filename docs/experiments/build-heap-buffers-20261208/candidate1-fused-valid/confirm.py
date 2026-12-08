import json,sys
from pathlib import Path
R=Path('/private/tmp/ruleix-build-heap-experiments-20261208/candidate1-fused-valid');s=(R/'driver.py').read_text();ns={'__name__':'confirmation_definitions'};exec(compile(s[:s.index('from types import SimpleNamespace')],str(R/'driver.py'),'exec'),ns)
r=ns['runner'];pair=R/'pair';dump=ns['REPO']/'.codex/data/production-dump.json';r.verify_prepared(pair)
rows=sum([json.loads(p.read_text()) for p in pair.glob('search-*/run-summary.json')],[]);stats=sum([json.loads(p.read_text()) for p in pair.glob('search-*/run-latency-significance.json')],[]);selected={}
for x in rows:
 if x['unit']=='ns/op' and x['delta_percent']>1 or x['unit']=='p99.9-ns/request' and x['delta_percent']>10:selected[x['benchmark']]=x
for x in stats:
 if x['state']=='slower':selected[x['benchmark']]=x
selected.setdefault('BenchmarkProductionBatch/Repeated/broad/5',{'reason':'Previously recurring positive mean for the superseded second-scan design; require independent confirmation even when current screen is neutral.'})
(R/'confirmation-selection.json').write_text(json.dumps({'criterion':'All initial mean increases above1%, p99.9 increases above10%, or exploratory slower latency flags; no sample pooling','cases':selected})+'\n')
groups={}
for name in selected:
 n=50000 if '/Fresh/' in name else 100000;groups.setdefault(n,[]).append(name)
for n,names in groups.items():r.measure(pair,dump,'confirm-'+str(n),n,names)
print('DONE independent confirmation',len(selected),'cases',flush=True)

import subprocess
subprocess.run(["python3","-u","-B",str(R/"confirm-build.py")],check=True)
