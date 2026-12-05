import json, statistics, re
from pathlib import Path
r=Path(__file__).parent
allrows={}
for group in ['matrix','eq','range','production','build','context','production-5m','native-5m','native-search-5m']:
 rows={}
 for p in r.glob('accept-'+group+'-*.txt'):
  if not re.fullmatch('accept-'+group+r'-\d+-(baseline|accepted)\.txt',p.name):continue
  v='baseline' if p.stem.endswith('baseline') else 'accepted'
  for line in p.read_text().splitlines():
   f=line.split()
   if len(f)<4 or not f[0].startswith('Benchmark'):continue
   d=rows.setdefault(f[0],{}).setdefault(v,{})
   for i in range(2,len(f)-1,2):
    try:d.setdefault(f[i+1],[]).append(float(f[i]))
    except ValueError:pass
 result={}
 for name,versions in rows.items():
  med={v:{k:statistics.median(a) for k,a in metrics.items()} for v,metrics in versions.items()}
  result[name]=med
  if len(med)==2:
   old,new=med['baseline'],med['accepted'];ratio=new['ns/op']/old['ns/op']
   if group!='matrix' or ratio>1.025:print(group,name,round(ratio,3),old,new)
 allrows[group]=result
(r/'scale-and-checkpoint-summary.json').write_text(json.dumps(allrows,separators=(',',':'))+'\n')
