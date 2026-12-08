import json,struct,hashlib
from pathlib import Path
R=Path('/private/tmp/ruleix-build-heap-experiments-20261208')
def macho(path):
 data=path.read_bytes();assert struct.unpack_from('<I',data)[0]==0xfeedfacf
 commands=struct.unpack_from('<I',data,16)[0];at=32;text=None;sym=None
 for _ in range(commands):
  kind,size=struct.unpack_from('<II',data,at)
  if kind==2:sym=struct.unpack_from('<IIII',data,at+8)
  if kind==0x19:
   count=struct.unpack_from('<I',data,at+64)[0]
   for i in range(count):
    p=at+72+i*80;name=data[p:p+16].split(b'\0')[0]
    if name==b'__text':addr,sz,offset=struct.unpack_from('<QQI',data,p+32);text=(addr,sz,offset)
  at+=size
 assert text and sym
 off,count,strings,ssize=sym;found={}
 for i in range(count):
  key,typ,sect,desc,addr=struct.unpack_from('<IBBHQ',data,off+i*16)
  if text[0]<=addr<text[0]+text[1] and key:
   name=data[strings+key:data.index(b'\0',strings+key)].decode(errors='replace');found[name]=addr
 ordered=sorted(set(found.values()));ends=dict(zip(ordered,ordered[1:]+[text[0]+text[1]]));result={}
 for name,addr in found.items():
  start=text[2]+addr-text[0];body=data[start:start+ends[addr]-addr];result[name]={'address':addr,'size':len(body),'sha256':hashlib.sha256(body).hexdigest()}
 return result
base=macho(R/'candidate1/pair/baseline.test');out={}
for label in ['candidate1','candidate1-preserved','candidate1-fused-valid']:
 candidate=macho(R/label/'pair/candidate.test');names=[n for n in base if 'github.com/typomaker/ruleix.' in n and n in candidate];samebody=[n for n in names if base[n]['sha256']==candidate[n]['sha256']];sameaddress=[n for n in names if base[n]['address']==candidate[n]['address']];out[label]={'ruleix_symbols':len(names),'identical_bytes':len(samebody),'same_address':len(sameaddress),'symbols':{n:{'baseline':base[n],'candidate':candidate[n]} for n in names}}
(R/'layout.json').write_text(json.dumps(out)+'\n')
for label,x in out.items():print(label,{k:v for k,v in x.items() if k!='symbols'})
