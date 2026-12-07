import importlib.util,json,re,shutil,subprocess,time
from pathlib import Path
R=Path('/private/tmp/ruleix-production-path');r=R/'grouping-asymmetric-clean';aa=R/'grouping-asymmetric-short-aa'
spec=importlib.util.spec_from_file_location('rank_dp',R/'rank_dp.py');dp=importlib.util.module_from_spec(spec);spec.loader.exec_module(dp)
(r/'short-replication-correction.json').write_text(json.dumps({'declared_unix':time.time(),'correction':'The original declaration intended 24 pairs but mistakenly described four ORDER cycles as 24 pairs. ORDER has three pairs, so four cycles produced only 12 pairs. Execute the missing four cycles for both A/A and A/B, then pool EVERY first and second sample to reach the originally declared 24 pairs. No timing-based exclusions or extra trials beyond that declared sample count.','original_cycles':4,'additional_cycles':4,'total_cycles':8,'total_samples_per_variant':24,'iterations_per_sample':2000000},indent=2)+'\n')
for phase,first,label in [(aa,'precise-aa','precise-aa-completion'),(r,'precise-ab','precise-ab-completion')]:
 pair=phase/'pair'
 subprocess.run(['python3','-u','-B',str(R/'run-observed.py'),'measure','--output',str(pair),'--dump',str(Path('.codex/data/production-dump.json').resolve()),'--suite','review','--label',label,'--cycles','4','--iterations','2000000','--pattern','^BenchmarkRedundantTypedMiss$/^Source8$/^Width5$/^anchor$'],check=True)
 subprocess.run(['python3','-B','docs/experiments/cardinality-work/summarize.py',str(pair/label),'run'],check=True);dp.summarize(pair/label)
 out=pair/(first+'-pooled24');out.mkdir();records=[];identity=None
 for offset,name in [(0,first),(24,label)]:
  source=pair/name;meta=json.loads((source/'metadata.json').read_text());ids={v:meta['prepared'][v]['binary_sha256'] for v in ['baseline','candidate']}
  if identity is not None:assert ids==identity
  identity=ids;copied=0
  for p in source.glob('run-*-*.txt'):
   m=re.fullmatch(r'run-(\d+)-(baseline|candidate)\.txt',p.name)
   if not m:continue
   target=f'run-{int(m[1])+offset}-{m[2]}.txt';shutil.copyfile(p,out/target);records.append({'source':name+'/'+p.name,'output':target});copied+=1
  assert copied==24
 (out/'metadata.json').write_text(json.dumps({'iterations':2000000,'reason':'All 24 originally declared samples per variant, corrected from the erroneous four-cycle count to eight cycles; all first and completion samples retained.','binary_sha256':identity,'runs':records},indent=2)+'\n')
 subprocess.run(['python3','-B','docs/experiments/cardinality-work/summarize.py',str(out),'run'],check=True);dp.summarize(out)
print('ORIGINALLY DECLARED 24 PAIRS COMPLETE',flush=True)
