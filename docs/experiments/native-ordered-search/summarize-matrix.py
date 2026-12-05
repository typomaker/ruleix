import statistics,json,sys
from pathlib import Path
r=Path(__file__).parent;prefix=sys.argv[1] if len(sys.argv)>1 else 'matrix'
rows={}
for p in r.glob(prefix+'-*.txt'):
 v='before' if any(t in p.name for t in ['before-', 'baseline', 'base-ranked']) else 'after'
 for line in p.read_text().splitlines():
  if not line.startswith('Benchmark') or len(line.split()) < 8:continue
  fields=line.split();d=rows.setdefault(fields[0],{}).setdefault(v,{'time':[],'bytes':[],'allocs':[]});d['time'].append(float(fields[2]));d['bytes'].append(float(fields[4]));d['allocs'].append(float(fields[6]))
result={}
for key,data in rows.items():
 if len(data)<2:continue
 med={v:{metric:statistics.median(values) for metric,values in fields.items()} for v,fields in data.items()}
 ratio=med['after']['time']/med['before']['time'];result[key]={'ratio':ratio,**med}
for key,entry in sorted(result.items(),key=lambda x:-x[1]['ratio']):
 print(f"{entry['ratio']:6.3f}",key,'ns',entry['before']['time'],entry['after']['time'],'B',entry['before']['bytes'],entry['after']['bytes'],'alloc',entry['before']['allocs'],entry['after']['allocs'])
(r/(prefix+'-summary.json')).write_text(json.dumps(result,indent=2)+'\n')
