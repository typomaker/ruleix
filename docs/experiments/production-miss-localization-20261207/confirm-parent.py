import importlib.util,json
from pathlib import Path
R=Path('/private/tmp/ruleix-miss-localization-20261207');REPO=Path('/Users/albertsultanov/Project/ruleix');pair=R/'last-parent'
spec=importlib.util.spec_from_file_location('r',REPO/'docs/experiments/release-v0101-compare/run.py');r=importlib.util.module_from_spec(spec);spec.loader.exec_module(r)
m=json.loads((pair/'prepared.json').read_text());r.BASELINE=m['baseline']['revision'];r.CANDIDATE=m['candidate']['revision'];r.verify_prepared(pair)
r.measure(pair,REPO/'.codex/data/production-dump.json','independent-confirmation',500000,['BenchmarkProductionBatch/Repeated/zero/1','BenchmarkProductionBatch/Repeated/storezero/1'])
