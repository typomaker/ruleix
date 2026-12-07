import re,json
from pathlib import Path
R=Path('/private/tmp/ruleix-miss-localization-20261207');d=R/'last-parent/profile-zero1'
def parse(p):
 out={};name=None
 for l in p.read_text().splitlines():
  if l.startswith('TEXT '):name=l.split('(SB)')[0][5:];out[name]=[]
  elif name:
   m=re.match(r'\s+\S+:\d+\s+(0x[0-9a-f]+)\s+([0-9a-f]{8})\s+(.+)',l)
   if m:out[name].append({'pc':int(m[1],16),'hex':m[2],'instruction':m[3].strip()})
 return out
a,b=[parse(d/(v+'-assembly.txt')) for v in ['baseline','candidate']];results=[]
for n in a.keys() & b.keys():
 if not ('productionDumpOffer' in n or n.endswith('resetLocal')):continue
 diffs=[]
 for i,(x,y) in enumerate(zip(a[n],b[n])):
  if x['instruction']!=y['instruction']:diffs.append({'offset':i*4,'baseline':x['instruction'],'candidate':y['instruction']})
 results.append({'symbol':n,'baseline_instructions':len(a[n]),'candidate_instructions':len(b[n]),'baseline_pc':a[n][0]['pc'],'candidate_pc':b[n][0]['pc'],'text_differences':diffs})
(R/'assembly-review.json').write_text(json.dumps(results)+'\n')
for x in results:
 ds=x['text_differences']; print(x['symbol'].split(']).')[-1][:55],x['baseline_instructions'],x['candidate_instructions'],'different',len(ds))
 for v in ds[:4]:print(' ',v)
