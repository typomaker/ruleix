import json,importlib.util
from pathlib import Path
R=Path('/private/tmp/ruleix-miss-cause-20261208');REPO=Path('/Users/albertsultanov/Project/ruleix');spec=importlib.util.spec_from_file_location('r',REPO/'docs/experiments/release-v0101-compare/run.py');r=importlib.util.module_from_spec(spec);spec.loader.exec_module(r);selection=[]
old={x['variant']:{v['benchmark'] for v in x['initial']} for x in json.loads((R/'tail-confirm-selection.json').read_text())}
for variant in ['nil-cache','nil-working']:
 pair=R/variant;meta=json.loads((pair/'prepared.json').read_text());r.BASELINE=meta['baseline']['revision'];r.CANDIDATE=meta['candidate']['revision'];r.verify_prepared(pair)
 rows=sum([json.loads(p.read_text()) for p in pair.glob('full-*/run-summary.json')],[]);risks=[x for x in rows if x['unit']=='p99.9-ns/request' and x['delta_percent']>10 and x['benchmark'] not in old[variant]]
 selection.append({'variant':variant,'criterion':'All remaining initial p99.9 increases above10%, excluding already independently repeated cases; selected from original full matrices only','initial':risks})
 (R/'tail-remaining-selection.json').write_text(json.dumps(selection)+'\n')
 if risks:r.measure(pair,REPO/'.codex/data/production-dump.json','tail-remaining-independent',50000,[x['benchmark'] for x in risks])
print('DONE all initial tails above10% independently repeated',flush=True)
