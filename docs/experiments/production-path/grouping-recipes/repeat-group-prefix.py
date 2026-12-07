import fcntl,hashlib,json,re,shutil,subprocess,time
from pathlib import Path
R=Path('/private/tmp/ruleix-production-path');r=R/'grouping-prefix';pair=r/'pair'
original=json.loads((pair/'confirm-combined/run-latency-significance.json').read_text())
flags=[x for x in original if x['state']=='slower']
assert len(flags)==3
(r/'repeat-declaration.json').write_text(json.dumps({'declared_at_unix':time.time(),'reason':'One independent reproduction of all three remaining flags. Repeat the complete affected count partitions with identical binaries, patterns and iterations; combine every original and repeat sample without timing-based exclusions. Other disjoint case partitions retain their original six samples.','flags':flags,'partitions':[20000,100000]},indent=2)+'\n')
for count in [20000,100000]:
 source=pair/('confirm-'+str(count));label='confirm-repeat-'+str(count);meta=json.loads((source/'metadata.json').read_text())
 subprocess.run(['python3','-B',str(R/'run-observed.py'),'measure','--output',str(pair),'--dump',str(Path('.codex/data/production-dump.json').resolve()),'--suite','review','--label',label,'--iterations',str(count),'--pattern',meta['pattern']],check=True)
 for script,args in [('docs/experiments/cardinality-work/summarize.py',[str(pair/label),'run']),('docs/experiments/public-production/significance.py',[str(pair/label)])]:subprocess.run(['python3','-B',script,*args],check=True)
for count in [20000,100000]:
 out=pair/('confirm-pooled-'+str(count));out.mkdir();records=[];identity=None
 for offset,label in [(0,'confirm-'+str(count)),(12,'confirm-repeat-'+str(count))]:
  source=pair/label;meta=json.loads((source/'metadata.json').read_text());ids={v:meta['prepared'][v]['binary_sha256'] for v in ['baseline','candidate']}
  if identity is not None:assert ids==identity
  identity=ids
  accepted=0
  for p in source.glob('run-*-*.txt'):
   m=re.fullmatch(r'run-(\d+)-(baseline|candidate)\.txt',p.name)
   if not m:continue
   name=f'run-{int(m[1])+offset}-{m[2]}.txt';shutil.copyfile(p,out/name);accepted+=1
   records.append({'output':name,'source':label+'/'+p.name,'sha256':hashlib.sha256(p.read_bytes()).hexdigest()})
  assert accepted==12
 (out/'metadata.json').write_text(json.dumps({'iterations':count,'binary_sha256':identity,'reason':'All twelve samples per version from one predeclared independent reproduction, no timing-based exclusions.','runs':records},indent=2)+'\n')
 with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
  fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
  for script,args in [('docs/experiments/cardinality-work/summarize.py',[str(out),'run']),('docs/experiments/public-production/significance.py',[str(out)])]:subprocess.run(['python3','-B',script,*args],check=True)
combined=pair/'confirm-combined';combined.rename(pair/'confirm-combined-initial6');combined.mkdir();rows=[];sig=[];keys=set()
for label in ['confirm-pooled-20000','confirm-50000','confirm-pooled-100000']:
 source=pair/label
 for p in source.glob('run-summary*.json'):
  for x in json.loads(p.read_text()):
   key=(x['benchmark'],x['unit']);assert key not in keys;keys.add(key);rows.append(x)
 sig+=json.loads((source/'run-latency-significance.json').read_text())
for i in range(0,len(rows),400):(combined/('run-summary-'+str(i//400)+'.json')).write_text(json.dumps(rows[i:i+400],indent=2)+'\n')
(combined/'run-latency-significance.json').write_text(json.dumps(sig,indent=2)+'\n')
(combined/'metadata.json').write_text(json.dumps({'method':'Disjoint calibrated cases; twelve samples per version for repeated 20000/100000 partitions, original six for the unflagged 50000 partition. All original samples retained.','sources':['confirm-pooled-20000','confirm-50000','confirm-pooled-100000']},indent=2)+'\n')
print('POOLED CONFIRMATION FINISHED; slower flags:',sum(x['state']=='slower' for x in sig),flush=True)
