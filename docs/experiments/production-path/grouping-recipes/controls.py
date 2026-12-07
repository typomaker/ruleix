import json,subprocess,sys
from pathlib import Path
phase=sys.argv[1];r=Path('/private/tmp/ruleix-production-path')/phase
sel=[f'BenchmarkProductionBatch/{kind}/{m}/{n}' for kind in ['Fresh','Repeated'] for m in ['mixed','tiny','medium','broad','zero','storezero','slotzero','intersectzero'] for n in [1,5,15,100]]
sel+=['BenchmarkRedundantBetweenPrefix','BenchmarkRedundantBetween','BenchmarkRedundantTypedMiss','BenchmarkRedundantNonanchor','BenchmarkRedundantProductionMiss','BenchmarkRedundantEq','BenchmarkRedundantMiss','BenchmarkAdaptiveSmall','BenchmarkAdaptivePrefix','BenchmarkAdaptivePrefixWide','BenchmarkAdaptivePrefixWideUnique','BenchmarkAdaptiveMissing']
sel += [f'BenchmarkAdaptiveBatch/Source{s}/Remain{n}/{m}/{w}' for s,n,m in [(64,64,'repeat'),(64,64,'distinct'),(32,32,'repeat'),(8,1,'day-narrow'),(32,2,'range-empty'),(16,8,'varied'),(16,8,'boundary-equal'),(64,64,'boundary-equal'),(32,32,'varied')] for w in [16,100]]
if Path('redundant_scope_benchmark_test.go').exists():sel+=['BenchmarkRedundantScope']
if Path('redundant_tiny_benchmark_test.go').exists():sel+=['BenchmarkRedundantTiny']
group_slow=[]
if Path('redundant_grouping_benchmark_test.go').exists():
 modes=['interleaved','contiguous','tail-different','nil-mix','prefix-nil','all-nil','range-miss','eq-miss','late-oversize']
 def selected(g,w,m):
  if w in [63,64]:return g in [3,4,5,7,8,9,15,16,32] and m in ['interleaved','contiguous','eq-miss','range-miss']
  if g>w and w==16:return False
  if m=='contiguous':return g>1
  if m=='tail-different':return g==2
  if m=='nil-mix':return g in [2,8,128]
  if m=='prefix-nil':return g in [1,128]
  if m=='all-nil':return g==1
  if m=='late-oversize':return g in [2,128]
  return True
 for g in [1,2,3,4,5,7,8,9,15,16,32,128]:
  for w in [16,63,64,100,128]:
   for m in modes:
    if not selected(g,w,m):continue
    name=f'BenchmarkRedundantGrouping/Groups{g}/Width{w}/{m}'
    if m=='late-oversize':group_slow.append((g,name))
    else:sel.append(name)
(r/'controls-selection.json').write_text(json.dumps({'ordinary_iterations':10000,'ordinary':sel,'fallback':group_slow,'calibration':'Initial source128/width128 fallback ~444424 ns/call; 300 calls target 133 ms. Repeated two-group fallbacks use 1000 calls. Other controls retain their calibrated production count.'},indent=2)+'\n')
jobs=[('controls',10000,sel)]
if group_slow:
 jobs += [('group-fallback-short',1000,[name for g,name in group_slow if g==2]),('group-fallback-wide',300,[name for g,name in group_slow if g==128])]
jobs += [('cold-build',1,['BenchmarkProductionDumpBuildProbe']),('repeated-build',12,['BenchmarkProductionDumpBuildProbe']),('retained',12,['BenchmarkProductionDumpRetainedProbe'])]
for label,n,names in jobs:
 subprocess.run(['python3','-B','/private/tmp/ruleix-production-path/measure.py',phase,label,str(n),*names],check=True)
