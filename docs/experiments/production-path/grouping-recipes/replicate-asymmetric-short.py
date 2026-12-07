import copy,importlib.util,json,os,subprocess,time
from pathlib import Path
R=Path('/private/tmp/ruleix-production-path');phase='grouping-asymmetric-clean';r=R/phase
spec=importlib.util.spec_from_file_location('rank_dp',R/'rank_dp.py');dp=importlib.util.module_from_spec(spec);spec.loader.exec_module(dp);dp.validate(r/'rank-dp-validation.json')
aa=R/'grouping-asymmetric-short-aa';pair=aa/'pair';pair.mkdir(parents=True)
metadata=json.loads((r/'pair/prepared.json').read_text());metadata['candidate']=copy.deepcopy(metadata['baseline']);metadata.pop('candidate_snapshot',None);metadata['aa_explanation']='Both variants hardlink the exact original c0 baseline binary from grouping-asymmetric-clean; input/harness identities unchanged. Independent processes still initialize their own runtime state.'
(pair/'prepared.json').write_text(json.dumps(metadata)+'\n')
for v in ['baseline','candidate']:os.link(r/'pair/baseline.test',pair/(v+'.test'))
(r/'short-replication-declaration.json').write_text(json.dumps({'declared_unix':time.time(),'purpose':'Fixed 24 pairs (four predefined order cycles) at 2 million calls, ~200ms per process, for both identical-binary A/A and original parent/candidate A/B. Broader independent process replication addresses variation seen between 10ms and adequately timed controls. Preserve all prior evidence; do not infer a layout/hash-seed cause from variance alone.','cycles':4,'samples_per_variant':24,'iterations_per_sample':2000000,'statistic':'Same exact rank permutation distribution, computed by validated integer DP instead of enumerating C(48,24) subsets.'},indent=2)+'\n')
for output,label in [(pair,'precise-aa'),(r/'pair','precise-ab')]:
 subprocess.run(['python3','-u','-B',str(R/'run-observed.py'),'measure','--output',str(output),'--dump',str(Path('.codex/data/production-dump.json').resolve()),'--suite','review','--label',label,'--cycles','4','--iterations','2000000','--pattern','^BenchmarkRedundantTypedMiss$/^Source8$/^Width5$/^anchor$'],check=True)
 subprocess.run(['python3','-B','docs/experiments/cardinality-work/summarize.py',str(output/label),'run'],check=True)
 dp.summarize(output/label)
print('FIXED SHORT A/A AND A/B REPLICATION FINISHED',flush=True)
