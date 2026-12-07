import copy,hashlib,json,os,subprocess
from pathlib import Path
R=Path('/private/tmp/ruleix-production-path');r=R/'grouping-aa';pair=r/'pair';pair.mkdir(parents=True)
original=R/'grouping-prefix/pair';meta=json.loads((original/'prepared.json').read_text());baseline=original/'baseline.test'
assert hashlib.sha256(baseline.read_bytes()).hexdigest()==meta['baseline']['binary_sha256']
for v in ['baseline','candidate']:os.link(baseline,pair/(v+'.test'))
meta['candidate']=copy.deepcopy(meta['baseline']);meta.pop('candidate_snapshot',None)
meta['negative_control']={'kind':'A/A, identical hardlinked parent binary on both sides. No candidate production code is executed.','original_prepared_sha256':hashlib.sha256((original/'prepared.json').read_bytes()).hexdigest(),'reason':'Quantify process/system variability before deciding whether the new blanket OS CPU cutoff is justified.'}
(pair/'prepared.json').write_text(json.dumps(meta,indent=2)+'\n')
jobs={20000:['BenchmarkProductionBatch/Fresh/mixed/100','BenchmarkProductionBatch/Fresh/medium/100','BenchmarkProductionBatch/Fresh/intersectzero/100','BenchmarkRedundantMiss/Source2/Width100/hit'],50000:['BenchmarkRedundantGrouping/Groups3/Width100/interleaved','BenchmarkRedundantGrouping/Groups3/Width128/contiguous','BenchmarkRedundantGrouping/Groups2/Width100/tail-different','BenchmarkRedundantTypedMiss/Source8/Width15/hit'],100000:['BenchmarkRedundantGrouping/Groups3/Width16/interleaved','BenchmarkRedundantGrouping/Groups3/Width16/contiguous','BenchmarkRedundantGrouping/Groups3/Width16/eq-miss','BenchmarkRedundantGrouping/Groups2/Width16/tail-different','BenchmarkRedundantTypedMiss/Source2/Width1/later','BenchmarkRedundantEq/String/distinct','BenchmarkProductionBatch/Repeated/slotzero/1']}
(r/'selection.json').write_text(json.dumps({'method':'Preselected flagged changed and unchanged paths, identical code. Counts use baseline timing; six pairs each. No timing-based exclusions.','cases':jobs},indent=2)+'\n')
import re
for count,names in jobs.items():
 label='aa-'+str(count);pattern='|'.join('^'+re.escape(x).replace('/','$/^')+'$' for x in names)
 subprocess.run(['python3','-B',str(R/'run-observed.py'),'measure','--output',str(pair),'--dump',str(Path('.codex/data/production-dump.json').resolve()),'--suite','review','--label',label,'--iterations',str(count),'--pattern',pattern],check=True)
 for script,args in [('docs/experiments/cardinality-work/summarize.py',[str(pair/label),'run']),('docs/experiments/public-production/significance.py',[str(pair/label)])]:subprocess.run(['python3','-B',script,*args],check=True)
print('A/A CONTROL FINISHED',flush=True)
