import json,struct,sys
from pathlib import Path
R=Path('/private/tmp/ruleix-miss-cause-20261208')
def symbols(p):
 b=p.read_bytes();magic,cpu,sub,filetype,ncmds,sizeofcmds,flags,res=struct.unpack_from('<8I',b);assert magic==0xfeedfacf
 offset=32
 for _ in range(ncmds):
  cmd,size=struct.unpack_from('<II',b,offset)
  if cmd==2:_,_,symoff,nsyms,stroff,strsize=struct.unpack_from('<6I',b,offset)
  offset+=size
 out={}
 for i in range(nsyms):
  name,type,sect,desc,value=struct.unpack_from('<IBBHQ',b,symoff+i*16)
  end=b.find(b'\0',stroff+name);n=b[stroff+name:end].decode(errors='replace').lstrip('_')
  if n.startswith('github.com/typomaker/ruleix.'):out[n]=value
 return out
result={}
for label in ['clock-pair','move-shared','move-reset','nil-cache','nil-working']:
 for v in ['baseline','candidate']:
  p=R/label/(v+'.test')
  if not p.exists():continue
  d=symbols(p);wanted={k:hex(v) for k,v in d.items() if 'localNodeCache).reset' in k or 'bitmapPool).resetLocal' in k or k.endswith('batchSharedBoundMask')};result[label+'/'+v]=wanted
(R/'symbol-addresses.json').write_text(json.dumps(result,indent=2)+'\n')
print(json.dumps(result,indent=2))
