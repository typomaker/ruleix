import json,subprocess,sys
from pathlib import Path
R=Path('/private/tmp/ruleix-production-path');phase=sys.argv[1];r=R/phase;pair=r/'pair'
names=json.loads((r/'confirmation-selection.json').read_text())
means={x['benchmark']:x['baseline'] for p in (pair/'controls').glob('run-summary*.json') for x in json.loads(p.read_text()) if x['unit']=='ns/op'}
choices={20000:[],50000:[],100000:[]};records=[]
for name in names:
 mean=means.get(name,0)
 needed=200000000/mean if mean else 100000
 count=next((x for x in choices if x>=needed),100000)
 if name in ['BenchmarkProductionBatch/Fresh/mixed/100','BenchmarkProductionBatch/Fresh/intersectzero/100']:count=100000
 choices[count].append(name);records.append({'benchmark':name,'baseline_ns':mean,'iterations':count,'expected_timed_ms':mean*count/1000000})
(r/'confirmation-calibration.json').write_text(json.dumps({'method':'Use only frozen full-matrix baseline medians, target 200ms; buckets 20000/50000/100000, min 2x full matrix. Retain 100000 for primary production mixed and empty-intersection. All flags retained; no selection by candidate timing. Every case gets six interleaved pairs.','records':records},indent=2)+'\n')
for count,names in choices.items():
 if not names:continue
 subprocess.run(['python3','-B',str(R/'measure.py'),phase,'confirm-'+str(count),str(count),*names],check=True)
out=pair/'confirm-combined';out.mkdir();summaries=[];significance=[];keys=set();sources=[]
for count,names in choices.items():
 if not names:continue
 directory=pair/('confirm-'+str(count))
 for p in directory.glob('run-summary*.json'):
  for x in json.loads(p.read_text()):
   key=(x['benchmark'],x['unit']);assert key not in keys;keys.add(key);summaries.append(x)
 significance+=json.loads((directory/'run-latency-significance.json').read_text())
 sources.append({'label':directory.name,'iterations':count,'benchmarks':names})
for i in range(0,len(summaries),400):(out/('run-summary-'+str(i//400)+'.json')).write_text(json.dumps(summaries[i:i+400],indent=2)+'\n')
(out/'run-latency-significance.json').write_text(json.dumps(significance,indent=2)+'\n')
(out/'metadata.json').write_text(json.dumps({'method':'Disjoint calibrated case partitions, not pooled samples. Each metric retains its original six samples per version, counts and p-values.','sources':sources},indent=2)+'\n')
print('Completed all calibrated confirmations; slower flags:',sum(x['state']=='slower' for x in significance),flush=True)
