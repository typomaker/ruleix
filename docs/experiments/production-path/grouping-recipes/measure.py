import re,subprocess,sys
from pathlib import Path
phase,label,n,*names=sys.argv[1:];r=Path('/private/tmp/ruleix-production-path')/phase
if phase == 'eq-final' and label == 'confirm':
 names += ['BenchmarkRedundantEq/String/absent','BenchmarkRedundantProductionMiss/mixed/Width5','BenchmarkRedundantTypedMiss/Source64/Width100/intersection','BenchmarkRedundantTypedMiss/Source8/Width100/intersection','BenchmarkRedundantTypedMiss/Source64/Width100/later']
if phase == 'between-final' and label == 'confirm':
 names += ['BenchmarkAdaptiveBatch/Source16/Remain8/boundary-equal/16','BenchmarkRedundantMiss/Source64/Width5/anchor','BenchmarkRedundantMiss/Source8/Width1/equality']
if phase == 'grouping-final' and label == 'confirm':
 names += ['BenchmarkProductionBatch/Repeated/tiny/15','BenchmarkRedundantGrouping/Groups2/Width128/contiguous','BenchmarkRedundantProductionMiss/activity/Width15']
pattern='|'.join('^'+re.escape(x).replace('/','$/^')+'$' for x in names)
subprocess.run(['python3','-B','/private/tmp/ruleix-production-path/run-observed.py','measure','--output',str(r/'pair'),'--dump',str(Path('.codex/data/production-dump.json').resolve()),'--suite','review','--label',label,'--iterations',n,'--pattern',pattern],check=True)
for script,args in [('docs/experiments/cardinality-work/summarize.py',[str(r/'pair'/label),'run']),('docs/experiments/public-production/significance.py',[str(r/'pair'/label)])]:subprocess.run(['python3','-B',script,*args],check=True)
