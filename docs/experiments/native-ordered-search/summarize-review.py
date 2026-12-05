import json,statistics
from pathlib import Path
r=Path(__file__).parent;rows={}
for prefix in ['review-view','inactive-view']:
 for p in r.glob(prefix+'-*-*-*.txt'):
  v='baseline' if p.stem.endswith('baseline') else 'view'
  for line in p.read_text().splitlines():
   f=line.split()
   if len(f)<8 or not f[0].startswith('Benchmark'):continue
   d=rows.setdefault(f[0],{}).setdefault(v,{'ns/op':[],'B/op':[],'allocs/op':[]})
   for k,i in [('ns/op',2),('B/op',4),('allocs/op',6)]:d[k].append(float(f[i]))
result={}
for n,vs in rows.items():
 med={v:{k:statistics.median(a) for k,a in d.items()} for v,d in vs.items()};a,b=med['baseline'],med['view'];ratio=b['ns/op']/a['ns/op'];result[n]={'medians':med,'ratio':ratio,'samples':vs};print(round(ratio,3),n,a,b)
(r/'review-summary.json').write_text(json.dumps(result,separators=(',',':'))+'\n')
