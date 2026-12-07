import sys,os,subprocess,hashlib,json,fcntl
from pathlib import Path
from types import SimpleNamespace
R=Path('/private/tmp/ruleix-miss-cause-20261208');ns={'__name__':'trial_definitions'};s=(R/'run.py').read_text();exec(compile(s[:s.index('phase=sys.argv[1];')],str(R/'run.py'),'exec'),ns)
r=ns['r'];REPO=ns['REPO'];MAIN=os.environ.get('RULEIX_CAUSE_ORIGIN',ns['MAIN']);variant=sys.argv[1];phase=sys.argv[2];r.BASELINE=r.public.git('rev-parse',os.environ.get('RULEIX_CAUSE_BASE',MAIN)).decode().strip();r.CANDIDATE=MAIN
if variant=='nil-working':ns['extras']['boundary_audit_test.go']=Path('/private/tmp/ruleix-release-main-audit-20261207/boundary_audit_test.go').read_bytes()
original=r.public.run

def run(cmd,target,env):
 if cmd[:2]==['go','-C'] and '-c' in cmd and Path(cmd[2]).name=='candidate-src':
  source=Path(cmd[2])
  if variant=='move-shared':
   p=source/'batch_between_rows.go';text=p.read_text();i=text.index('func batchSharedBoundMask(');body=text[i:];p.write_text(text[:i]);(source/'search_batch_bound_mask.go').write_text('package ruleix\n\n'+body)
   subprocess.run(['gofmt','-w',str(p),str(source/'search_batch_bound_mask.go')],check=True)
  elif variant=='move-reset':
   p=source/'local_cache.go';text=p.read_text();a=text.index('func (c *localNodeCache) reset(');b=text.index('\ntype cacheObservers struct',a);body=text[a:b];p.write_text(text[:a]+text[b:]);(source/'search_context_reset.go').write_text('package ruleix\n\n'+body)
   subprocess.run(['gofmt','-w',str(p),str(source/'search_context_reset.go')],check=True)
  elif variant in ('nil-cache','nil-working'):
   p=source/'local_cache.go';text=p.read_text();needle='func (c *localNodeCache) reset(pool *bitmapPool) {\n';assert text.count(needle)==1
   text=text.replace(needle,needle+'\t// Early misses and Typed-only requests leave these caches uninitialized.\n\t// Avoid copying and testing five empty interface values for every node.\n\tif c.equality == nil && c.ordered == nil && c.compareBy == nil && c.between == nil && c.exclusion == nil {\n\t\treturn\n\t}\n')
   p.write_text(text);subprocess.run(['gofmt','-w',str(p)],check=True)
  else:raise SystemExit(variant)
 return original(cmd,target,env)
r.public.run=run
pair=R/(variant+os.environ.get('RULEIX_CAUSE_LABEL',''));dump=REPO/'.codex/data/production-dump.json'
if phase=='prepare':
 pair.mkdir()
 with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
  fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB);r.public.prepare(SimpleNamespace(output=pair,baseline=r.BASELINE,candidate=MAIN,harness=r.HARNESS),r.environment(dump))
 p=pair/'prepared.json';d=json.loads(p.read_text());d['fixture_sha256'].update({n:hashlib.sha256(data).hexdigest() for n,data in ns['extras'].items()})
 for v in ['baseline','candidate']:d[v]['production_sha256']={p.name:hashlib.sha256(p.read_bytes()).hexdigest() for p in (pair/(v+'-src')).glob('*.go') if not p.name.endswith('_test.go')}
 d['candidate_patch']=variant;d['origin_is_not_unmodified_source']=True;p.write_text(json.dumps(d)+'\n')
elif phase=='measure':
 r.verify_prepared(pair);names=[f'BenchmarkProductionMissClock/{mode}/{clock}' for mode in ['zero','storezero'] for clock in ['inner','outer']]+[f'BenchmarkProductionBatch/Repeated/{mode}/1' for mode in ['zero','storezero']]
 if variant=='move-reset':names=[n for n in names if not n.endswith('/inner')]
 r.measure(pair,dump,'miss-controls',500000,names)
 if variant!='move-reset':r.measure(pair,dump,'hit-controls',5000,['BenchmarkProductionBatch/Fresh/mixed/100','BenchmarkProductionBatch/Fresh/tiny/100','BenchmarkProductionBatch/Fresh/broad/100','BenchmarkProductionBatch/Repeated/mixed/1','BenchmarkProductionBatch/Repeated/broad/1','BenchmarkProductionBatch/Repeated/tiny/5'])
elif phase=='profile':r.profile(pair,dump,'outer-profile',5000000,'BenchmarkProductionMissClock/zero/outer')
else:raise SystemExit(phase)
