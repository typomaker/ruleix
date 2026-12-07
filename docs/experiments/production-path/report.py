import json,sys
from pathlib import Path
r=Path('/private/tmp/ruleix-production-path')/sys.argv[1]/'pair'/sys.argv[2]
for p in sorted(r.glob('run-latency-significance.json')):
 rows=json.loads(p.read_text());slow=[x for x in rows if x['state']=='slower'];print('Slower flags:',len(slow))
 for x in slow:print(x)
for p in sorted(r.glob('run-summary*.json')):
 for x in json.loads(p.read_text()):
  if x['unit']=='ns/op' and ('Fresh/' in x['benchmark'] or 'ProductionMiss' in x['benchmark'] or x['benchmark'].startswith('BenchmarkRedundantEq')):print(x['benchmark'],x['baseline'],x['candidate'],round(x['delta_percent'],2))
