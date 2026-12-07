import importlib.util,json,sys
from pathlib import Path
R=Path('/private/tmp/ruleix-production-path');r=R/sys.argv[1]
spec=importlib.util.spec_from_file_location('stats','docs/experiments/cardinality-work/significance.py');stats=importlib.util.module_from_spec(spec);spec.loader.exec_module(stats)
labels=sys.argv[2:] or ['controls','group-fallback-short','group-fallback-wide','cold-build','repeated-build','retained','confirm-combined']
rows=[]
for label in labels:
 files=list((r/'pair'/label).glob('run-summary*.json'));assert files,label
 for p in files:
  for x in json.loads(p.read_text()):
   if x['unit'] not in ['B/op','allocs/op','retained-B/index']:continue
   a,b=x['samples']['baseline'],x['samples']['candidate']
   pv=stats.rank_pvalue(a,b) if x['baseline']!=x['candidate'] else 1
   state='not resolved'
   if pv<.05 and x['baseline']!=x['candidate']:state='increased' if x['candidate']>x['baseline'] else 'decreased'
   rows.append({'label':label,'benchmark':x['benchmark'],'unit':x['unit'],'baseline':x['baseline'],'candidate':x['candidate'],'delta_percent':x['delta_percent'],'p_two_sided':pv,'state':state,'samples':x['samples']})
name='resource-significance-'+('-'.join(labels) if sys.argv[2:] else 'all')+'.json'
(r/name).write_text(json.dumps({'method':'Exploratory exact rank permutations, same implementation as latency evidence; no multiplicity correction. A positive first screen requires longer reproduction and profiles before a causal conclusion.','rows':rows},indent=2)+'\n')
for row in rows:
 if row['state']=='increased':print(json.dumps(row))
print('Recorded',len(rows),'resource metrics',flush=True)
