import fcntl,importlib.util,json,subprocess
from pathlib import Path
R=Path('/private/tmp/ruleix-miss-localization-20261207');REPO=Path('/Users/albertsultanov/Project/ruleix');pair=R/'split-ranked'
spec=importlib.util.spec_from_file_location('r',REPO/'docs/experiments/release-v0101-compare/run.py');r=importlib.util.module_from_spec(spec);spec.loader.exec_module(r)
meta=json.loads((pair/'prepared.json').read_text());r.BASELINE=meta['baseline']['revision'];r.CANDIDATE=meta['candidate']['revision'];dump=REPO/'.codex/data/production-dump.json';env=r.environment(dump)
r.profile(pair,dump,'profile-zero1',5000000,'BenchmarkProductionBatch/Repeated/zero/1')
with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
 fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
 for v in ['baseline','candidate']:
  d=pair/'profile-zero1';binary=pair/(v+'.test')
  r.public.run(['go','tool','pprof','-top','-nodecount=50','-tagfocus=phase=search',str(binary),str(d/(v+'.cpu'))],d/(v+'-search-cpu.txt'),env)
  r.public.run(['go','tool','objdump','-s',r'ruleix.*(searchBatch|batchContext|searchAllMatches|rankChildren|finishRankedAllMatches|batchLocalSearch|resetLocal|close|isEmptyKey|estimateCardinality|loadLocalQueryResult|cheapCardinality|lookupPlanningBitmap)',str(binary)],d/(v+'-assembly.txt'),env)
print('DONE diagnostic profiles and assembly',flush=True)
