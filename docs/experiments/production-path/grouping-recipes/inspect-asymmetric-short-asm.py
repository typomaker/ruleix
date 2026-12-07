import json,re
from pathlib import Path
R=Path('/private/tmp/ruleix-production-path');r=R/'grouping-asymmetric-clean/pair'
def read(v):
 out={};name=None
 for line in (r/(v+'-short-asm.txt')).read_text().splitlines():
  if line.startswith('TEXT '):
   name=line.split('TEXT ',1)[1].split('(SB)',1)[0];out[name]=[]
  elif name and '\t' in line:
   columns=[p.strip() for p in line.split('\t') if p.strip()]
   if len(columns)>=4:out[name].append(columns[-1])
 return out
def normalized(instruction):
 instruction=re.sub(r'0x[0-9a-f]{5,}', 'ADDRESS',instruction)
 return re.sub(r'ADRP -?\d+\(PC\)', 'ADRP ADDRESS(PC)',instruction)
a,b=read('baseline'),read('candidate');rows=[]
for name in sorted(a.keys()&b.keys()):
 if any(x in name for x in ['searchBatchChunk','searchBatchGroup']):continue
 aa,bb=a[name],b[name];differences=[{'index':i,'baseline':x,'candidate':y} for i,(x,y) in enumerate(zip(aa,bb)) if normalized(x)!=normalized(y)]
 rows.append({'function':name,'baseline_instruction_count':len(aa),'candidate_instruction_count':len(bb),'same_after_address_normalization':len(aa)==len(bb) and not differences,'remaining_differences':differences[:40],'baseline_first_instructions':aa[:5],'candidate_first_instructions':bb[:5]})
assert rows and all(x['baseline_instruction_count'] for x in rows)
(r.parent/'short-assembly-comparison.json').write_text(json.dumps({'method':'Compare disassembled instructions after absolute branch-address and ADRP page-relocation normalization. Other immediates remain visible. Remaining differences require inspection; this does not attribute timing to layout.','functions':rows},indent=2)+'\n')
for row in rows:print(row['function'],row['baseline_instruction_count'],row['candidate_instruction_count'],row['same_after_address_normalization'],row['remaining_differences'][:2])
