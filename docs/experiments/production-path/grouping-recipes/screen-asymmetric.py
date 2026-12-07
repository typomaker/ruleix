import subprocess
from pathlib import Path
R=Path('/private/tmp/ruleix-production-path');phase='grouping-asymmetric-clean'
subprocess.run(['python3','-B',str(R/'counter-crossover.py'),phase],check=True)
names=[]
for g in [1,2,3,4,5,7,8,9,15,16,32,128]:
 for w in [16,128]:
  if g>w and w==16:continue
  names.append(f'BenchmarkRedundantGrouping/Groups{g}/Width{w}/interleaved')
  if g>1:names.append(f'BenchmarkRedundantGrouping/Groups{g}/Width{w}/contiguous')
for g in [3,4,5,7,8,9,15,16]:
 for w in [63,64]:
  for mode in ['interleaved','contiguous','eq-miss','range-miss']:names.append(f'BenchmarkRedundantGrouping/Groups{g}/Width{w}/{mode}')
names+=['BenchmarkRedundantMiss/Source64/Width100/first','BenchmarkRedundantMiss/Source64/Width100/intersection','BenchmarkProductionBatch/Repeated/intersectzero/5','BenchmarkProductionBatch/Repeated/storezero/5','BenchmarkRedundantGrouping/Groups3/Width16/eq-miss','BenchmarkRedundantGrouping/Groups3/Width16/range-miss','BenchmarkRedundantGrouping/Groups128/Width128/eq-miss','BenchmarkRedundantGrouping/Groups2/Width128/nil-mix','BenchmarkRedundantGrouping/Groups2/Width128/tail-different','BenchmarkRedundantGrouping/Groups2/Width100/tail-different','BenchmarkRedundantGrouping/Groups15/Width64/range-miss','BenchmarkRedundantGrouping/Groups15/Width100/range-miss','BenchmarkRedundantGrouping/Groups8/Width128/nil-mix','BenchmarkRedundantGrouping/Groups1/Width128/all-nil','BenchmarkRedundantGrouping/Groups2/Width128/nil-mix','BenchmarkProductionBatch/Fresh/mixed/100','BenchmarkProductionBatch/Fresh/intersectzero/100','BenchmarkProductionBatch/Repeated/tiny/15','BenchmarkRedundantMiss/Source80/Width100/missing','BenchmarkRedundantNonanchor/Source64/Width1','BenchmarkRedundantTypedMiss/Source8/Width15/rowlater']
subprocess.run(['python3','-B',str(R/'measure.py'),phase,'screen','20000',*names],check=True)
