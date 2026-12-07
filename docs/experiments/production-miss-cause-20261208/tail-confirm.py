import json,importlib.util
from pathlib import Path
R=Path('/private/tmp/ruleix-miss-cause-20261208');REPO=Path('/Users/albertsultanov/Project/ruleix');spec=importlib.util.spec_from_file_location('r',REPO/'docs/experiments/release-v0101-compare/run.py');r=importlib.util.module_from_spec(spec);spec.loader.exec_module(r);selection=[]
for variant in ['nil-cache','nil-working']:
 pair=R/variant;meta=json.loads((pair/'prepared.json').read_text());r.BASELINE=meta['baseline']['revision'];r.CANDIDATE=meta['candidate']['revision'];r.verify_prepared(pair)
 rows=sum([json.loads(p.read_text()) for p in pair.glob('full-*/run-summary.json')],[]);risks=sorted([x for x in rows if x['unit']=='p99.9-ns/request' and x['delta_percent']>10],key=lambda x:x['delta_percent'],reverse=True)[:2]
 selection.append({'variant':variant,'criterion':'Top two initial p99.9 increases above10%, selected before independent repeat; no pooling','initial':risks})
 (R/'tail-confirm-selection.json').write_text(json.dumps(selection)+'\n')
 if risks:r.measure(pair,REPO/'.codex/data/production-dump.json','tail-independent',100000,[x['benchmark'] for x in risks])
print('DONE bounded independent tail confirmation',flush=True)
