import re,json,statistics
from pathlib import Path
r=Path(__file__).parent
names=['search','bulk-search','bulk-control','bulk-production','cached-search','cached-retained','5m']
summary={}
for prefix in names:
 values={}
 for p in sorted(r.glob(prefix+'-*.txt')):
  # The variant is always the last component.
  variant=p.stem.rsplit('-',1)[-1]
  for line in p.read_text().splitlines():
   if not line.startswith('Benchmark'):continue
   parts=line.split();name=parts[0];metrics={parts[i+1]:float(parts[i]) for i in range(2,len(parts)-1,2)}
   entry=values.setdefault(variant,{}).setdefault(name,{})
   for metric,value in metrics.items():entry.setdefault(metric,[]).append(value)
 result={}
 for variant,cohorts in values.items():
  result[variant]={name:{metric:{'samples':samples,'median':statistics.median(samples)} for metric,samples in metrics.items()} for name,metrics in cohorts.items()}
 summary[prefix]=result
(r/'summary.json').write_text(json.dumps(summary,indent=2)+'\n')
for prefix in ['bulk-search','bulk-control','bulk-production','cached-search','cached-retained','5m']:
 print(prefix)
 for v,cohorts in summary[prefix].items():
  print(v)
  for n,m in cohorts.items():print(n,{k:round(x['median'],2) for k,x in m.items()})
