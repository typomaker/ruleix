import re,json
from pathlib import Path
R=Path('/private/tmp/ruleix-build-heap-audit-20261208')
result={}
for mode in ['cold','clean-rebuild']:
 d=R/mode;data={}
 for metric in ['alloc_space','inuse_space']:
  rows=[]
  for line in (d/(metric+'-top.txt')).read_text().splitlines():
   m=re.match(r'^\s*(-?[\d.]+)B\s+\S+\s+\S+\s+(-?[\d.]+)B\s+\S+\s+(.+)$',line)
   if m:rows.append({'flat_bytes':float(m[1]),'cumulative_bytes':float(m[2]),'symbol':m[3],'short_symbol':re.sub(r'\[.*\]','[...]',m[3])})
  data[metric]=rows
  root=[x for x in rows if re.search(r'ruleix\.buildIndexPhysicalAliases\[',x['symbol']) and '.func' not in x['symbol']];assert len(root)==1;data[metric+'_build_total']=root[0]['cumulative_bytes']
 data['profile_run']=json.loads(next(x.split('BUILD_HEAP_AUDIT_JSON=',1)[1] for x in (d/'profile-run.txt').read_text().splitlines() if 'BUILD_HEAP_AUDIT_JSON=' in x));result[mode]=data
census={}
for line in (R/'census-run.txt').read_text().splitlines():
 if 'BUILD_HEAP_CENSUS=' not in line:continue
 mode,payload=line.split('BUILD_HEAP_CENSUS=',1)[1].split(':',1);census[mode]=json.loads(payload)
result['census']=census;(R/'attribution.json').write_text(json.dumps(result)+'\n')
for mode in ['cold','clean-rebuild']:
 d=result[mode];print(mode,'Build allocated',d['alloc_space_build_total'],'net retained',d['inuse_space_build_total'])
 for x in d['alloc_space'][:6]:print(x['flat_bytes'],x['short_symbol'])
