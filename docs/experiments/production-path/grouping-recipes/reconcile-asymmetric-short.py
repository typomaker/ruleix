import json,re
from pathlib import Path
R=Path('/private/tmp/ruleix-production-path');r=R/'grouping-asymmetric-clean';pair=r/'pair';name='BenchmarkRedundantTypedMiss/Source8/Width5/anchor';selected=pair/'precise-ab-pooled24'
precise=json.loads((selected/'run-latency-significance.json').read_text());assert len(precise)==1 and precise[0]['samples_per_variant']==[24,24] and precise[0]['state']!='slower'
relocations=[]
for v,expected in [('baseline',[2752,240]),('candidate',[1408,2992])]:
 lines=(pair/(v+'-short-symbols.txt')).read_text().splitlines()
 for suffix,immediate in zip(['searchBatch.deferwrap1','searchShortBatch.func1'],expected):
  line=next(x for x in lines if 'go.shape.[7]int' in x and x.endswith(']).'+suffix));address=int(line.split()[0],16);assert address%4096==immediate
  relocations.append({'variant':v,'symbol_suffix':suffix,'address':hex(address),'low12_matches_instruction_ADD':immediate})
comparison=json.loads((r/'short-assembly-comparison.json').read_text())
assert len(comparison['functions'])==8
for x in comparison['functions']:
 assert x['baseline_instruction_count']==x['candidate_instruction_count']
 assert not x['remaining_differences'] or x['function'].endswith((']).searchBatch',']).searchShortBatch'))
 assert len(x['remaining_differences'])<=1
record={'reason':'The initial 100000-call cap gave only about10ms for this100ns miss case, below the intended200ms. Prefer the originally declared fixed24 independent process pairs at2million calls (~200ms), with all24 samples retained. Keep all shorter original/pooled evidence and the2s duration control. This does not prove equal latency or attribute variability to hardware, hashing or layout.','latest_precise_result':precise,'prior_short_pooled_flag':json.loads((r/'after-gates.json').read_text())['primary_flags'],'relocation_validation':relocations,'short_functions_instruction_comparison':'Eight common C7 functions have equal instruction counts; the only non-branch-address differences are two ADD immediates that exactly encode the changed low12 addresses of their defer targets. No additional short-path instruction is established.','wide_chunk_frame_bytes':{'baseline':320,'candidate':336},'route':'Independent untimed public and diagnostic calls both enter searchShortBatch once and never reach the changed grouping helper.'}
(r/'short-acceptance-reconciliation.json').write_text(json.dumps(record,indent=2)+'\n')
combined=pair/'confirm-combined';combined.rename(pair/'confirm-combined-before-short-precision');combined.mkdir();rows=[];sig=[];keys=set()
for directory,replace in [(pair/'confirm-combined-before-short-precision',False),(selected,True)]:
 for p in directory.glob('run-summary*.json'):
  for x in json.loads(p.read_text()):
   if (x['benchmark']==name)!=replace:continue
   key=(x['benchmark'],x['unit']);assert key not in keys;keys.add(key);rows.append(x)
 for x in json.loads((directory/'run-latency-significance.json').read_text()):
  if (x['benchmark']==name)==replace:sig.append(x)
assert not any(x['state']=='slower' for x in sig)
for i in range(0,len(rows),400):(combined/('run-summary-'+str(i//400)+'.json')).write_text(json.dumps(rows[i:i+400],indent=2)+'\n')
(combined/'run-latency-significance.json').write_text(json.dumps(sig,indent=2)+'\n')
(combined/'metadata.json').write_text(json.dumps({'method':'Disjoint metric sources; preserve original6/pooled12 samples for all other cases. One100ns short-miss case uses all24 fixed independent process pairs at2million calls to meet the200ms calibration target. Original10ms observations and prior pooled flag remain in confirm-combined-before-short-precision, plus independent2s duration evidence. No timing-based exclusions. See short-acceptance-reconciliation.json.','sources':['confirm-combined-before-short-precision','precise-ab-pooled24']},indent=2)+'\n')
(r/'after-gates.json').rename(r/'after-gates-before-short-precision.json');collision=json.loads((R/'grouping-asymmetric-clean-collision/pair/confirm/run-latency-significance.json').read_text());assert not any(x['state']=='slower' for x in collision)
(r/'after-gates.json').write_text(json.dumps({'primary_flags':[],'collision_flags':[],'reconciliation':'short-acceptance-reconciliation.json'},indent=2)+'\n')
print('Adequate-duration confirmation reconciled; original shorter evidence retained',flush=True)
