import json,subprocess,time,fcntl
from pathlib import Path
R=Path('/private/tmp/ruleix-build-heap-experiments-20261208/candidate2');name='BenchmarkProductionBatch/Fresh/broad/100'
(R/'tail-selection.json').write_text(json.dumps({'case':name,'primary_metric':'p99.9-ns/request','reason':'Initial mean+1.09%/p999+2.75%; independent mean+0.63% unresolved but p999+3.46% exploratory p=.0303. One fixed12-process-per-variant focused series, no adaptive retry or sample pooling. Matched CPU/allocation profiles collected first.','iterations':50000,'processes_per_variant':12})+'\n')
while True:
 p=R/'checks/results.json'
 if p.exists():
  results=json.loads(p.read_text())
  if any(x['exit_code'] for x in results):raise SystemExit('Fix checks before focused tail comparison')
  if any(x['label']=='diff-check' for x in results):break
 time.sleep(2)
s=(R/'driver.py').read_text();ns={'__name__':'tail_definitions'};exec(compile(s[:s.index('from types import SimpleNamespace')],str(R/'driver.py'),'exec'),ns);r=ns['runner'];pair=R/'pair';dump=ns['REPO']/'.codex/data/production-dump.json';r.verify_prepared(pair)
r.profile(pair,dump,'fresh-broad-profile',50000,name)
with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
 fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
 for v in ['baseline','candidate']:
  d=pair/'fresh-broad-profile';r.public.run(['go','tool','pprof','-top','-nodecount=40','-tagfocus=phase=search',str(pair/(v+'.test')),str(d/(v+'.cpu'))],d/(v+'-search-cpu.txt'),r.environment(dump))
subprocess.run(['python3','-B',str(r.PUBLIC),'measure','--output',str(pair),'--dump',str(dump),'--suite','review','--cycles','4','--label','tail-fresh-broad','--iterations','50000','--pattern',r.pattern([name])],check=True)
r.summarize(pair/'tail-fresh-broad');print('DONE fixed tail check',flush=True)
