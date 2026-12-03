import subprocess,os,json,hashlib,time,statistics
from pathlib import Path
root=Path('/Users/albertsultanov/Project/ruleix');base=Path('/tmp/ruleix-immutable-vector');out=base/'results';out.mkdir(exist_ok=True)
binary=base/'vector.test'
metadata={'revision':subprocess.check_output(['git','rev-parse','HEAD'],cwd=root,text=True).strip(),'go':subprocess.check_output(['go','version'],text=True).strip(),'binary_sha256':hashlib.sha256(binary.read_bytes()).hexdigest(),'sources':{p.name:p.read_text()for p in root.glob('persistent_vector*.go')},'GOMAXPROCS':'4','samples':3}
(base/'metadata.json').write_text(json.dumps(metadata,indent=2)+'\n')
records=[]
for case,bench,versions,duration in [('storage','BenchmarkPersistentVectorStorage',['flat','paged'],'1x'),('patch16','BenchmarkPersistentVectorPatch16',['flat-snapshot','paged'],'100x'),('lookup','BenchmarkPersistentVectorLookup',['flat','paged'],'1s')]:
 for n in range(3):
  for version in versions if n%2==0 else list(reversed(versions)):
   command=[str(binary),'-test.run=^$','-test.bench=^'+bench+'$/^'+version+'$','-test.benchtime='+duration,'-test.count=1','-test.benchmem']
   print(case,n,version,flush=True)
   output=subprocess.check_output(command,cwd=root,env=dict(os.environ,GOMAXPROCS='4'),text=True)
   (out/(case+'-'+str(n)+'-'+version+'.txt')).write_text(output)
   lines=[l for l in output.splitlines()if l.startswith(bench+'/'+version+'-')];assert len(lines)==1,output
   fields=lines[0].split();metrics={fields[i+1]:float(fields[i])for i in range(2,len(fields),2)}
   records.append({'case':case,'version':version,'sample':n,'command':command,'metrics':metrics});(out/'samples.jsonl').write_text(''.join(json.dumps(r)+'\n'for r in records))
summary={}
for case in ['storage','patch16','lookup']:
 summary[case]={}
 for version in sorted({r['version']for r in records if r['case']==case}):
  rows=[r['metrics']for r in records if r['case']==case and r['version']==version]
  summary[case][version]={k:statistics.median(r[k]for r in rows)for k in rows[0]}
(out/'summary.json').write_text(json.dumps(summary,indent=2)+'\n')
print(json.dumps(summary),flush=True)
