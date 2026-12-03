import subprocess,os,json,hashlib,statistics
from pathlib import Path
root=Path('/Users/albertsultanov/Project/ruleix');base=Path('/tmp/ruleix-immutable-offsets');out=base/'results';out.mkdir(exist_ok=True)
binary=base/'offsets.test';new=[p for p in subprocess.check_output(['git','ls-files','--others','--exclude-standard'],cwd=root,text=True).splitlines()if p.endswith('.go')]
m={'revision':subprocess.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip(),'go':subprocess.check_output(['go','version'],text=True).strip(),'binary_sha256':hashlib.sha256(binary.read_bytes()).hexdigest(),'new_sources':{p:(root/p).read_text()for p in new},'source_hashes':{p.name:hashlib.sha256(p.read_bytes()).hexdigest()for p in root.glob('*.go')},'GOMAXPROCS':'4','samples':3}
(base/'metadata.json').write_text(json.dumps(m,indent=2)+'\n');records=[]
for key in ['uint64','uuid']:
 for query in ['hot','stride']:
  for n in range(3):
   for version in ['native','paged']if n%2==0 else['paged','native']:
    leaf=key+'/'+query+'/'+version;cmd=[str(binary),'-test.run=^$','-test.bench=^BenchmarkPersistentOffsetsLookup$/^'+key+'$/^'+query+'$/^'+version+'$','-test.benchtime=1s','-test.count=1','-test.benchmem']
    print(n,leaf,flush=True)
    output=subprocess.check_output(cmd,cwd=root,env=dict(os.environ,GOMAXPROCS='4'),text=True);(out/(key+'-'+query+'-'+str(n)+'-'+version+'.txt')).write_text(output)
    lines=[l for l in output.splitlines()if l.startswith('BenchmarkPersistentOffsetsLookup/'+leaf+'-')];assert len(lines)==1,output
    fields=lines[0].split();metrics={fields[i+1]:float(fields[i])for i in range(2,len(fields),2)};records.append({'key':key,'query':query,'version':version,'sample':n,'command':cmd,'metrics':metrics});(out/'samples.jsonl').write_text(''.join(json.dumps(r)+'\n'for r in records))
summary={}
for key in ['uint64','uuid']:
 summary[key]={}
 for query in ['hot','stride']:
  summary[key][query]={}
  for version in ['native','paged']:
   rows=[r['metrics']for r in records if r['key']==key and r['query']==query and r['version']==version];summary[key][query][version]={k:statistics.median(r[k]for r in rows)for k in rows[0]}
(out/'summary.json').write_text(json.dumps(summary,indent=2)+'\n');print(json.dumps(summary),flush=True)
