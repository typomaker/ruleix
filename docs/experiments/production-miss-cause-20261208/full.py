import sys,json
from pathlib import Path
R=Path('/private/tmp/ruleix-miss-cause-20261208');variant=sys.argv[1];sys.argv=['trial',variant,'full'];s=(R/'trial.py').read_text();ns={'__name__':'full_trial'};exec(compile(s[:s.index("if phase=='prepare':")],str(R/'trial.py'),'exec'),ns)
r=ns['r'];pair=ns['pair'];dump=ns['dump'];r.verify_prepared(pair)
names=r.selection()+[f'BenchmarkProductionBatch/Repeated/{mode}/100' for mode in ['zero','storezero','slotzero','intersectzero']]+[f'BenchmarkRedundantProductionMiss/{mode}/Width{w}' for mode in ['activity','slot','mixed'] for w in [1,5,15,100]]
if variant=='nil-working':
 patterns=['identical','rotate','unrelated','partial','alternating'];modes=['mixed','tiny','medium','broad','zero','storezero','slotzero','intersectzero',*patterns]
 names += [f'BenchmarkProductionBatch/Repeated/{m}/{w}' for m in patterns for w in [5,15,100]]+[f'BenchmarkAuditProductionBoundary/{m}/Width{w}' for m in modes for w in [16,32,64]]
assert len(names)==(106 if variant=='nil-working' else 52)
r.selection=lambda:names;groups,_=r.calibrate(pair,r.environment(dump))
for count,selected in groups.items():
 label='full-'+str(count);r.measure(pair,dump,label,count,selected)
 if variant=='nil-working':
  d=pair/label;assert (d/'baseline-digest.json.boundary.json').read_bytes()==(d/'candidate-digest.json.boundary.json').read_bytes()
print('DONE full matrix',variant,len(names),flush=True)
