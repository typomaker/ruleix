import json,statistics
from pathlib import Path
R=Path('/private/tmp/ruleix-build-heap-experiments-20261208/candidate1-fused-valid')
result={}
for section in ['latency','memory']:
 records=json.loads((R/section/'results.json').read_text());result[section]={}
 for scenario in ['cold','warm-rebuild','clean-rebuild']:
  result[section][scenario]={}
  for v in ['baseline','candidate']:
   selected=[x for x in records if x['scenario']==scenario and x['variant']==v]
   numeric=[k for k,value in selected[0]['measured'].items() if isinstance(value,(int,float))]
   result[section][scenario][v]={k:statistics.median(x['measured'][k] for x in selected) for k in numeric}
for phase in ['search','confirm']:
 paths=list((R/'pair').glob(phase+'-*/run-summary.json'))
 result[phase]={'rows':sum([json.loads(p.read_text()) for p in paths],[]),'significance':sum([json.loads(p.read_text()) for p in (R/'pair').glob(phase+'-*/run-latency-significance.json')],[])}
(R/'analysis.json').write_text(json.dumps(result)+'\n')
print('Summary written')
