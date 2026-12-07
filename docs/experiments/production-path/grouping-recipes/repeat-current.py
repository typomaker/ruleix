import fcntl,hashlib,json,re,shutil,subprocess,sys,time
from pathlib import Path
R=Path('/private/tmp/ruleix-production-path');r=R/sys.argv[1];pair=r/'pair'
combined=pair/'confirm-combined'
original=json.loads((combined/'run-latency-significance.json').read_text())
flags=[x for x in original if x['state']=='slower']
assert flags,'No unresolved flags; no further repeat justified'
meta=json.loads((combined/'metadata.json').read_text())
flagged={x['benchmark'] for x in flags}
sources=meta['sources'];affected=[s for s in sources if flagged.intersection(s['benchmarks'])]
(r/'repeat-declaration.json').write_text(json.dumps({'declared_at_unix':time.time(),'reason':'One independent reproduction of every remaining flagged metric. Repeat whole affected count partitions with identical binaries/patterns/iterations. Pool ALL original and repeated samples, without timing-based exclusions. Unaffected partitions retain six samples.','flags':flags,'partitions':affected},indent=2)+'\n')
selected={s['label']:s for s in affected}
labels=[]
for src in sources:
 label=src['label'];source=pair/label
 if label not in selected:labels.append(label);continue
 count=src['iterations'];repeat=label+'-repeat';m=json.loads((source/'metadata.json').read_text())
 subprocess.run(['python3','-B',str(R/'run-observed.py'),'measure','--output',str(pair),'--dump',str(Path('.codex/data/production-dump.json').resolve()),'--suite','review','--label',repeat,'--iterations',str(count),'--pattern',m['pattern']],check=True)
 for script,args in [('docs/experiments/cardinality-work/summarize.py',[str(pair/repeat),'run']),('docs/experiments/public-production/significance.py',[str(pair/repeat)])]:subprocess.run(['python3','-B',script,*args],check=True)
 pooled=label+'-pooled';out=pair/pooled;out.mkdir();records=[];identity=None
 for offset,name in [(0,label),(12,repeat)]:
  directory=pair/name;m=json.loads((directory/'metadata.json').read_text());ids={v:m['prepared'][v]['binary_sha256'] for v in ['baseline','candidate']}
  if identity is not None:assert ids==identity
  identity=ids;accepted=0
  for p in directory.glob('run-*-*.txt'):
   match=re.fullmatch(r'run-(\d+)-(baseline|candidate)\.txt',p.name)
   if not match:continue
   target=f'run-{int(match[1])+offset}-{match[2]}.txt';shutil.copyfile(p,out/target);accepted+=1
   records.append({'output':target,'source':name+'/'+p.name,'sha256':hashlib.sha256(p.read_bytes()).hexdigest()})
  assert accepted==12
 (out/'metadata.json').write_text(json.dumps({'iterations':count,'binary_sha256':identity,'reason':'All twelve samples per version from one predeclared independent reproduction, no timing-based exclusions.','runs':records},indent=2)+'\n')
 with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
  fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
  for script,args in [('docs/experiments/cardinality-work/summarize.py',[str(out),'run']),('docs/experiments/public-production/significance.py',[str(out)])]:subprocess.run(['python3','-B',script,*args],check=True)
 labels.append(pooled)
combined.rename(pair/'confirm-combined-initial6');combined.mkdir();rows=[];sig=[];keys=set()
for label in labels:
 source=pair/label
 for p in source.glob('run-summary*.json'):
  for x in json.loads(p.read_text()):
   key=(x['benchmark'],x['unit']);assert key not in keys;keys.add(key);rows.append(x)
 sig+=json.loads((source/'run-latency-significance.json').read_text())
for i in range(0,len(rows),400):(combined/('run-summary-'+str(i//400)+'.json')).write_text(json.dumps(rows[i:i+400],indent=2)+'\n')
(combined/'run-latency-significance.json').write_text(json.dumps(sig,indent=2)+'\n')
(combined/'metadata.json').write_text(json.dumps({'method':'Disjoint calibrated cases; twelve samples per version for repeated partitions, six for others. Every original sample retained.','sources':labels},indent=2)+'\n')
print('POOLED CONFIRMATION FINISHED; slower flags:',sum(x['state']=='slower' for x in sig),flush=True)
