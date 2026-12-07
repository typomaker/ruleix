import importlib.util,json,sys
from pathlib import Path
R=Path('/private/tmp/ruleix-production-path');r=R/sys.argv[1];pair=r/'pair'
spec=importlib.util.spec_from_file_location('stats','docs/experiments/cardinality-work/significance.py');stats=importlib.util.module_from_spec(spec);spec.loader.exec_module(stats)
def data(label):
 return {(x['benchmark'],x['unit']):x for p in (pair/label).glob('run-summary*.json') for x in json.loads(p.read_text())}
confirm=data('confirm-combined');assert confirm,'Final calibrated evidence missing'
records=[];flags=[]
for label in ['controls',*[p.name for p in pair.glob('group-fallback-*') if p.is_dir()],'retained']:
 source=data(label);assert source,label
 for key,first in source.items():
  if key[1] not in ['B/op','allocs/op','retained-B/index']:continue
  # Every positive initial Search movement must have an explicit reproduction.
  x=first;selected=label
  if label!='retained' and first['candidate']>first['baseline']:
   assert key in confirm,('Allocation increase lacks longer reproduction',label,key)
  if label!='retained' and key in confirm:x=confirm[key];selected='confirm-combined'
  pv=1
  if x['candidate']>x['baseline']:pv=stats.rank_pvalue(x['samples']['baseline'],x['samples']['candidate'])
  row={'source':selected,'initial_source':label,'benchmark':key[0],'unit':key[1],'baseline':x['baseline'],'candidate':x['candidate'],'p_two_sided_if_increased':pv,'confirmed_increase':x['candidate']>x['baseline'] and pv<.05}
  records.append(row)
  if row['confirmed_increase']:flags.append(row)
(r/'resource-gates.json').write_text(json.dumps({'method':'All initial positive Search resource movements require longer confirmation; prefer every available calibrated sample for Search. Retained heap uses the lifecycle probe. Same exact rank test as latency. Confirmed positive signals block acceptance pending reproduction/profiles/correction. Unresolved movements do not prove equality.','flags':flags,'metrics':records},indent=2)+'\n')
for x in flags:print(json.dumps(x))
assert not flags,'Unresolved confirmed resource increases require investigation'
print('RESOURCE GATES PASSED',len(records),'metrics; no confirmed Search/retained increase',flush=True)
