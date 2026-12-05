import fcntl,importlib.util,json,math,os,re,subprocess
from pathlib import Path
import argparse
parser=argparse.ArgumentParser(description='Sequential dispatch audit '+__file__)
parser.add_argument('output',type=Path)
parser.add_argument('--dump',type=Path,required=True)
args=parser.parse_args()
ROOT=args.output.resolve()
SOURCE='78c08691d46c7bd71521de9e0650b320d720cafe'
HARNESS=(ROOT/'harness-revision.txt').read_text().strip()
RUNNER=['python3','-B','docs/experiments/dispatch-audit/run.py']
DUMP=str(args.dump.resolve())
spec=importlib.util.spec_from_file_location('public_runner',Path('docs/experiments/public-production/run.py').resolve())
public=importlib.util.module_from_spec(spec);spec.loader.exec_module(public)
ENV=dict(os.environ,GOMAXPROCS='1',GOGC='100',RULEIX_PRODUCTION_DUMP=DUMP)
SELECTION={
 'specialized-only': [('eq-repeat',[100]),('eq-unique-miss',[100]),('compact-repeat',[100]),('compact-unique',[100]),('source-64',[100])],
 'no-eq-reuse': [('eq-repeat',[100]),('eq-unique-miss',[100]),('eq-wide-repeat',[100]),('eq-wide-unique',[100]),('compact-unique-store-empty',[100]),('compact-unique-store-hit',[100])],
 'generic-operands': [('eq-repeat',[100]),('eq-unique-miss',[100]),('compact-repeat',[100]),('compact-unique',[100]),('compact-unique-store-empty',[100])],
 'no-capability-guard': [('nine-repeat',[100]),('nine-unique-miss',[100]),('ordinary-repeat',[100]),('excluded',[100])],
 'short-2': [('eq-repeat',[2,4,5,15,16]),('eq-unique-miss',[2,4,5,15]),('compact-repeat',[2,4,5,15])],
 'no-short': [('eq-repeat',[5,15,16]),('compact-repeat',[5,15,16]),('compact-unique',[5,15])],
 'fixed-anchor': [('eq-wide-repeat',[100]),('eq-wide-unique',[100]),('compact-repeat',[100]),('compact-unique',[100]),('source-64',[100])],
 'no-boundary-reuse': [('compact-repeat',[100]),('compact-varied',[100]),('compact-unique',[100]),('source-64',[100])],
 'expensive-first': [('compact-repeat',[100]),('compact-unique',[100]),('compact-empty',[100]),('compact-unique-store-empty',[100]),('compact-unique-store-hit',[100])],
 'no-empty-group': [('tiny-groups-empty',[100]),('tiny-groups-hit',[100]),('group-growth',[100])],
 'no-native-batch': [('native-gte-small',[16,100]),('native-gte-repeat',[16,100]),('native-gte-unique',[16,100])],
 'no-exclusion-call': [('eq-repeat',[100]),('compact-repeat',[100]),('source-64',[100]),('eq-unique-miss',[100])],
 'no-anchor-reuse': [('eq-repeat',[100]),('eq-wide-repeat',[100]),('compact-repeat',[100]),('tiny-groups-hit',[100])],
 'no-wildcard-merge': [('native-wildcard',[2,100])],
 'no-small-native': [('native-gte-small',[2,16,100])],
 'typed-only': [('eq-repeat',[100]),('eq-unique-miss',[100]),('compact-repeat',[100]),('compact-unique',[100]),('tiny-groups-hit',[100])],
 'local': [('eq-repeat',[100]),('eq-unique-miss',[100]),('nine-repeat',[100]),('ordinary-repeat',[100]),('source-64',[100]),('wildcard',[100])],
}

def cases(selection):return [(name,n) for name,ns in selection for n in ns]
def pattern(items):return '|'.join('^BenchmarkDispatchAudit$/^'+re.escape(name)+'$/^'+str(n)+'$' for name,n in items)
def parse(path):
 result={}
 for line in path.read_text().splitlines():
  parts=line.split()
  if parts and parts[0].startswith('BenchmarkDispatchAudit/'):
   name,length=parts[0].split('/')[1:3];length=re.sub(r'-\d+$','',length)
   result[(name,int(length))]=float(parts[2])
 return result

def run_pilot(pair,variant,items,base):
 directory=pair/'pilot';directory.mkdir()
 records=[]
 with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
  fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
  for label in (['baseline','candidate'] if base is None else ['candidate']):
   cmd=[str(pair/(label+'.test')),'-test.run=^$','-test.bench='+pattern(items),'-test.benchtime=100x','-test.cpu=1','-test.benchmem']
   records.append(public.run(cmd,directory/(label+'.txt'),ENV))
  public.write_json(directory/'metadata.json',{'purpose':'Iteration calibration only, not paired acceptance latency.','runs':records})
 return parse(directory/'baseline.txt') if base is None else base,parse(directory/'candidate.txt')

shared=None;base_times=None
for variant,selection in SELECTION.items():
 pair=ROOT/('v2-'+variant)
 cmd=RUNNER+['prepare','--variant',variant,'--output',str(pair),'--baseline',SOURCE,'--candidate',SOURCE,'--harness',HARNESS]
 if shared:cmd+=['--reuse-baseline',str(shared)]
 print('PREPARE',variant,flush=True)
 subprocess.run(cmd,check=True)
 items=cases(selection)
 if base_times is None:
  all_items=[(name,n) for name in ['eq-repeat','eq-unique-miss','eq-wide-repeat','eq-wide-unique','nine-repeat','nine-unique-miss','compact-repeat','compact-varied','compact-unique','compact-empty','compact-unique-store-empty','compact-unique-store-hit','ordinary-repeat','source-64','source-65','wildcard','excluded','first-missing','all-missing','group-growth','tiny-groups-empty','tiny-groups-hit','native-eq','native-wildcard','native-gte-small','native-gte-repeat','native-gte-unique'] for n in [2,4,5,15,16,100]]
  base_times,after=run_pilot(pair,variant,all_items,None);shared=pair
 else:_,after=run_pilot(pair,variant,items,base_times)
 groups={}
 for item in items:
  if item not in after or item not in base_times:raise RuntimeError('Missing pilot '+str(item))
  target=max(20,min(20000,int(150000000/max(base_times[item],after[item]))))
  n=max(x for x in [20,50,100,200,500,1000,2000,5000,10000,20000] if x<=target)
  groups.setdefault(n,[]).append(item)
 public.write_json(pair/'iteration-plan.json',{'target_max_mean_time_ns':150000000,'cap':20000,'rule':'Same count for both routes, slowest pilot sets count; no fixed million-call suites.','groups':{str(k):v for k,v in groups.items()}})
 for n,selected in groups.items():
  label='review-'+str(n)
  print('MEASURE',variant,n,selected,flush=True)
  subprocess.run(RUNNER+['measure','--variant',variant,'--output',str(pair),'--dump',DUMP,'--suite','review','--label',label,'--iterations',str(n),'--pattern',pattern(selected)],check=True)
  subprocess.run(['python3','-B','docs/experiments/cardinality-work/summarize.py',str(pair/label),'run'],check=True)
  subprocess.run(['python3','-B','docs/experiments/public-production/significance.py',str(pair/label)],check=True)
 print('DONE',variant,flush=True)
