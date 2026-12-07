import json,importlib.util,os
from pathlib import Path
R=Path('/private/tmp/ruleix-miss-cause-20261208');REPO=Path('/Users/albertsultanov/Project/ruleix');pair=R/'parent-fixed';pair.mkdir()
a=json.loads((R/'clock-pair/prepared.json').read_text());b=json.loads((R/'nil-cache/prepared.json').read_text());assert a['fixture_sha256']==b['fixture_sha256']
for v,source in [('baseline',R/'clock-pair'),('candidate',R/'nil-cache')]:
 (pair/(v+'-src')).symlink_to(source/(v+'-src'),target_is_directory=True);os.link(source/(v+'.test'),pair/(v+'.test'))
meta=dict(b);meta['baseline']=a['baseline'];meta['candidate']=b['candidate'];meta['note']='Reuse matching frozen harness images, not samples; this is a fresh independent interleaved comparison.';(pair/'prepared.json').write_text(json.dumps(meta)+'\n')
spec=importlib.util.spec_from_file_location('r',REPO/'docs/experiments/release-v0101-compare/run.py');r=importlib.util.module_from_spec(spec);spec.loader.exec_module(r);r.BASELINE=meta['baseline']['revision'];r.CANDIDATE=meta['candidate']['revision'];dump=REPO/'.codex/data/production-dump.json';r.verify_prepared(pair)
r.measure(pair,dump,'miss-confirmation',500000,['BenchmarkProductionBatch/Repeated/zero/1','BenchmarkProductionBatch/Repeated/storezero/1'])
r.measure(pair,dump,'production-confirmation',20000,[f'BenchmarkProductionBatch/Fresh/{m}/100' for m in ['mixed','medium','broad']])
