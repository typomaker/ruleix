import json,importlib.util
from pathlib import Path
R=Path('/private/tmp/ruleix-miss-cause-20261208');REPO=Path('/Users/albertsultanov/Project/ruleix');pair=R/'nil-cache';spec=importlib.util.spec_from_file_location('r',REPO/'docs/experiments/release-v0101-compare/run.py');r=importlib.util.module_from_spec(spec);spec.loader.exec_module(r);meta=json.loads((pair/'prepared.json').read_text());r.BASELINE=meta['baseline']['revision'];r.CANDIDATE=meta['candidate']['revision'];r.verify_prepared(pair)
rows=sum([json.loads(p.read_text()) for p in pair.glob('full-*/run-summary.json')],[]);risks=[x for x in rows if x['unit']=='ns/op' and x['delta_percent']>1];assert len(risks)==2
(R/'mean-confirm-selection.json').write_text(json.dumps({'criterion':'All positive main/fix initial mean deltas above1%; selected before independent repeat','initial':risks})+'\n')
r.measure(pair,REPO/'.codex/data/production-dump.json','mean-independent',50000,[x['benchmark'] for x in risks])
