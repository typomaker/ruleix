import json,subprocess,time
from pathlib import Path
R=Path('/private/tmp/ruleix-build-heap-experiments-20261208/candidate1-fused-valid')
(R/'precision-selection.json').write_text(json.dumps({'case':'BenchmarkProductionBatch/Repeated/broad/5','reason':'Previously recurring positive mean; current screen +0.02%, independent six-process confirmation +1.14% without rank resolution. One fixed larger process sample before acceptance, no adaptive retries.','iterations':100000,'processes_per_variant':12,'pool_samples_with_other_series':False})+'\n')
while True:
 p=R/'checks/results.json'
 if p.exists():
  results=json.loads(p.read_text())
  if any(x['exit_code'] for x in results):raise SystemExit('Fix checks before precision benchmark')
  if any(x['label']=='diff-check' for x in results):break
 time.sleep(2)
s=(R/'driver.py').read_text();ns={'__name__':'precision_definitions'};exec(compile(s[:s.index('from types import SimpleNamespace')],str(R/'driver.py'),'exec'),ns);r=ns['runner'];pair=R/'pair';r.verify_prepared(pair)
subprocess.run(['python3','-B',str(r.PUBLIC),'measure','--output',str(pair),'--dump',str(ns['REPO']/'.codex/data/production-dump.json'),'--suite','review','--cycles','4','--label','precision-broad5','--iterations','100000','--pattern',r.pattern(['BenchmarkProductionBatch/Repeated/broad/5'])],check=True)
r.summarize(pair/'precision-broad5')
print('DONE fixed precision series',flush=True)
