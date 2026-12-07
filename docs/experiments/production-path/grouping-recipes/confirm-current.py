import json,subprocess,sys
from pathlib import Path
R=Path('/private/tmp/ruleix-production-path');phase=sys.argv[1];r=R/phase;pair=r/'pair'
# Predeclare confirmation cases from screen/focused controls and all full flags.
names=['BenchmarkProductionBatch/Fresh/mixed/100','BenchmarkProductionBatch/Fresh/intersectzero/100','BenchmarkProductionBatch/Repeated/tiny/15','BenchmarkRedundantMiss/Source80/Width100/missing','BenchmarkRedundantNonanchor/Source64/Width1','BenchmarkRedundantTypedMiss/Source8/Width15/rowlater','BenchmarkRedundantMiss/Source64/Width100/first','BenchmarkRedundantMiss/Source64/Width100/intersection','BenchmarkProductionBatch/Repeated/intersectzero/5','BenchmarkProductionBatch/Repeated/storezero/5']
if phase.startswith('grouping-'):
 for g in [1,2,3,4,5,7,8,9,15,16,32,128]:
  for w in [16,128]:
   if g>w and w==16:continue
   names.append(f'BenchmarkRedundantGrouping/Groups{g}/Width{w}/interleaved')
   if g>1:names.append(f'BenchmarkRedundantGrouping/Groups{g}/Width{w}/contiguous')
 for g in [3,4,5,7,8,9,15,16]:
  for w in [63,64]:
   for mode in ['interleaved','contiguous']:names.append(f'BenchmarkRedundantGrouping/Groups{g}/Width{w}/{mode}')
 names += ['BenchmarkRedundantGrouping/Groups128/Width128/eq-miss','BenchmarkRedundantGrouping/Groups2/Width128/nil-mix','BenchmarkRedundantGrouping/Groups1/Width128/all-nil','BenchmarkRedundantGrouping/Groups2/Width128/tail-different','BenchmarkRedundantGrouping/Groups2/Width100/tail-different','BenchmarkRedundantGrouping/Groups15/Width64/range-miss','BenchmarkRedundantGrouping/Groups15/Width100/range-miss','BenchmarkRedundantGrouping/Groups8/Width128/nil-mix']
if phase.startswith('scope'):
 names += [f'BenchmarkRedundantScope/Scope{s}/Width100/{m}' for s in [4,64] for m in ['hit','first-empty','later-empty','varied','dense']]
if phase.startswith('tiny'):
 names += ['BenchmarkRedundantTiny/Source1/Width100/Groups100/hit/AnchorLastfalse','BenchmarkRedundantTiny/Source2/Width100/Groups1/hit/AnchorLastfalse','BenchmarkRedundantTiny/Source2/Width100/Groups1/last-empty/AnchorLasttrue','BenchmarkRedundantTiny/Source2/Width100/Groups1/eq-only/AnchorLastfalse']
full_paths=[pair/'controls',*pair.glob('group-fallback-*')]
means={};minimum={};flags=[]
for directory in full_paths:
 if not directory.exists():continue
 n=10000 if directory.name=='controls' else 1000 if directory.name.endswith('short') else 300
 for p in directory.glob('run-summary*.json'):
  for x in json.loads(p.read_text()):
   if x['unit']=='ns/op':means[x['benchmark']]=x['baseline'];minimum[x['benchmark']]=2*n
 flags += [x for x in json.loads((directory/'run-latency-significance.json').read_text()) if x['state']=='slower']
 for p in directory.glob('run-summary*.json'):
  for x in json.loads(p.read_text()):
   if x['unit'] in ['B/op','allocs/op'] and x['candidate']>x['baseline']:
    flags.append(x)
# Preserve screen flags even when the broad screen does not flag them.
screen=pair/'screen/run-latency-significance.json'
if screen.exists():flags += [x for x in json.loads(screen.read_text()) if x['state']=='slower']
names=list(dict.fromkeys(names+[x['benchmark'] for x in flags]))
(r/'allocation-confirmation-selection.json').write_text(json.dumps([x for x in flags if x['unit'] in ['B/op','allocs/op']],indent=2)+'\n')
(r/'confirmation-selection.json').write_text(json.dumps(names,indent=2)+'\n')
choices={600:[],2000:[],20000:[],50000:[],100000:[]};records=[]
for name in names:
 mean=means.get(name,0);needed=max(200000000/mean if mean else 100000,minimum.get(name,20000))
 count=next((x for x in choices if x>=needed),100000)
 if name in ['BenchmarkProductionBatch/Fresh/mixed/100','BenchmarkProductionBatch/Fresh/intersectzero/100']:count=100000
 choices[count].append(name);records.append({'benchmark':name,'baseline_ns':mean,'iterations':count,'expected_timed_ms':mean*count/1000000})
(r/'confirmation-calibration.json').write_text(json.dumps({'method':'Baseline-only 200ms target, >=2x initial full-matrix calls per case, max100000. Fallbacks retain their own initial counts. Fixed primary production100000. All exploratory flags retained; six interleaved pairs each.','records':records},indent=2)+'\n')
for count,selected in choices.items():
 if selected:subprocess.run(['python3','-B',str(R/'measure.py'),phase,'confirm-'+str(count),str(count),*selected],check=True)
out=pair/'confirm-combined';out.mkdir();summaries=[];significance=[];keys=set();sources=[]
for count,selected in choices.items():
 if not selected:continue
 directory=pair/('confirm-'+str(count))
 for p in directory.glob('run-summary*.json'):
  for x in json.loads(p.read_text()):
   key=(x['benchmark'],x['unit']);assert key not in keys;keys.add(key);summaries.append(x)
 significance+=json.loads((directory/'run-latency-significance.json').read_text())
 sources.append({'label':directory.name,'iterations':count,'benchmarks':selected})
for i in range(0,len(summaries),400):(out/('run-summary-'+str(i//400)+'.json')).write_text(json.dumps(summaries[i:i+400],indent=2)+'\n')
(out/'run-latency-significance.json').write_text(json.dumps(significance,indent=2)+'\n')
(out/'metadata.json').write_text(json.dumps({'method':'Disjoint calibrated case partitions, not pooled samples. Six original samples per version.','sources':sources},indent=2)+'\n')
print('Completed calibrated confirmations; slower flags:',sum(x['state']=='slower' for x in significance),flush=True)
