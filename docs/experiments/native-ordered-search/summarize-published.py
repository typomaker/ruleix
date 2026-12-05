"""Reduce matched samples without discarding adverse observations."""
import json,re,statistics
from pathlib import Path
r=Path(__file__).parent;result={};adverse=[]
for group in ['matrix','eq','range','focus','production','context','build']:
 rows={}
 for p in r.glob('published-'+group+'-*.txt'):
  if not re.fullmatch('published-'+group+r'-\d+-(baseline|published)\.txt',p.name):continue
  version='baseline' if p.stem.endswith('baseline') else 'published'
  for line in p.read_text().splitlines():
   f=line.split()
   if len(f)<4 or not f[0].startswith('Benchmark'):continue
   d=rows.setdefault(f[0],{}).setdefault(version,{})
   for i in range(2,len(f)-1,2):
    try:d.setdefault(f[i+1],[]).append(float(f[i]))
    except ValueError:pass
 out={}
 for name,versions in rows.items():
  medians={v:{metric:statistics.median(samples) for metric,samples in metrics.items()} for v,metrics in versions.items()}
  out[name]={'medians':medians,'samples':versions}
  if len(medians)<2:continue
  old,new=medians['baseline'],medians['published'];ratio=new['ns/op']/old['ns/op']
  if group not in ['context','build'] and (ratio>1.05 or new.get('B/op',0)>old.get('B/op',0)+8 or new.get('allocs/op',0)>old.get('allocs/op',0)+.1):
   adverse.append({'group':group,'name':name,'ratio':ratio,'baseline':old,'published':new,'time_samples_overlap':min(versions['published']['ns/op'])<=max(versions['baseline']['ns/op'])})
  if group!='matrix' or ratio>1.025:print(group,name,round(ratio,3),old,new)
 result[group]=out
(r/'published-summary.json').write_text(json.dumps(result,separators=(',',':'))+'\n')
(r/'published-gate.json').write_text(json.dumps(adverse,separators=(',',':'))+'\n')
print('Signals for review:',len(adverse))
