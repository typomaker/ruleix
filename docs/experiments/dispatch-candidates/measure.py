import fcntl,importlib.util,json,os,re,subprocess,sys
from pathlib import Path
root=Path(sys.argv[1]).resolve();pair=root/'pair'
runner=['python3','-B','docs/experiments/dispatch-candidates/run.py']
dump=str(Path('.codex/data/production-dump.json').resolve())
env=dict(os.environ,GOMAXPROCS='1',GOGC='100',RULEIX_PRODUCTION_DUMP=dump)
# Per-candidate selections are stored explicitly beside all raw measurements.
selections=json.loads((root/'selection.json').read_text())
def pattern(items):return '|'.join('^'+re.escape(item).replace('/','$/^')+'$' for item in items)
spec=importlib.util.spec_from_file_location('public',Path('docs/experiments/public-production/run.py').resolve());public=importlib.util.module_from_spec(spec);spec.loader.exec_module(public)
pilot=pair/'pilot';pilot.mkdir();times={}
with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
 fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
 records=[]
 for variant in ['baseline','candidate']:
  output=pilot/(variant+'.txt');records.append(public.run([str(pair/(variant+'.test')),'-test.run=^$','-test.bench='+pattern(selections),'-test.benchtime=100x','-test.cpu=1','-test.benchmem'],output,env))
  for line in output.read_text().splitlines():
   parts=line.split()
   if parts and parts[0].startswith('Benchmark') and len(parts)>3:
    name=re.sub(r'-\d+$','',parts[0]);times[name]=max(times.get(name,0),float(parts[2]))
 public.write_json(pilot/'metadata.json',{'purpose':'Calibration only, excluded from acceptance','runs':records})
groups={}
for name in selections:
 target=max(20,min(20000,int(150000000/times[name])))
 n=max(x for x in [20,50,100,200,500,1000,2000,5000,10000,20000] if x<=target)
 groups.setdefault(n,[]).append(name)
public.write_json(root/'iteration-plan.json',groups)
for n,items in groups.items():
 label='review-'+str(n)
 subprocess.run(runner+['measure','--output',str(pair),'--dump',dump,'--suite','review','--label',label,'--iterations',str(n),'--pattern',pattern(items)],check=True)
 subprocess.run(['python3','-B','docs/experiments/cardinality-work/summarize.py',str(pair/label),'run'],check=True)
 subprocess.run(['python3','-B','docs/experiments/public-production/significance.py',str(pair/label)],check=True)
print('MEASUREMENTS COMPLETE',flush=True)
