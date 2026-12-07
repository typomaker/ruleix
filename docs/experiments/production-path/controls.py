import json,subprocess,sys
from pathlib import Path
phase=sys.argv[1];r=Path('/private/tmp/ruleix-production-path')/phase
sel=[f'BenchmarkProductionBatch/{kind}/{m}/{n}' for kind in ['Fresh','Repeated'] for m in ['mixed','tiny','medium','broad','zero','storezero','slotzero','intersectzero'] for n in [1,5,15,100]]
sel+=['BenchmarkRedundantBetweenPrefix','BenchmarkRedundantBetween','BenchmarkRedundantTypedMiss','BenchmarkRedundantNonanchor','BenchmarkRedundantProductionMiss','BenchmarkRedundantEq','BenchmarkRedundantMiss','BenchmarkAdaptiveSmall','BenchmarkAdaptivePrefix','BenchmarkAdaptivePrefixWide','BenchmarkAdaptivePrefixWideUnique','BenchmarkAdaptiveMissing']
sel += [f'BenchmarkAdaptiveBatch/Source{s}/Remain{n}/{m}/{w}' for s,n,m in [(64,64,'repeat'),(64,64,'distinct'),(32,32,'repeat'),(8,1,'day-narrow'),(32,2,'range-empty'),(16,8,'varied'),(16,8,'boundary-equal'),(64,64,'boundary-equal'),(32,32,'varied')] for w in [16,100]]
(r/'controls-selection.json').write_text(json.dumps(sel,indent=2)+'\n')
for label,n,names in [('controls',10000,sel),('cold-build',1,['BenchmarkProductionDumpBuildProbe']),('repeated-build',12,['BenchmarkProductionDumpBuildProbe']),('retained',12,['BenchmarkProductionDumpRetainedProbe'])]:
 subprocess.run(['python3','-B','/private/tmp/ruleix-production-path/measure.py',phase,label,str(n),*names],check=True)
