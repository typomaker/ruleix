import json,os,subprocess
from pathlib import Path
import argparse
parser=argparse.ArgumentParser(description='Sequential dispatch audit '+__file__)
parser.add_argument('output',type=Path)
parser.add_argument('--dump',type=Path,required=True)
args=parser.parse_args()
ROOT=args.output.resolve()
RUN=['python3','-B','docs/experiments/dispatch-audit/run.py']
DUMP=str(args.dump.resolve())
SELECT={
 'no-eq-reuse':('eq-unique-miss',200000),
 'no-boundary-reuse':('compact-unique',100000),
 'expensive-first':('compact-unique-store-empty',200000),
 'no-capability-guard':('nine-repeat',50000),
 'short-2':('compact-repeat',200000),
 'no-empty-group':('tiny-groups-empty',50000),
 'no-native-batch':('native-gte-unique',2000),
 'no-exclusion-call':('eq-repeat',200000),
 'no-wildcard-merge':('native-wildcard',20000),
}
for variant,(case,n) in SELECT.items():
 pair=ROOT/('v2-'+variant)
 length=2 if variant=='short-2' else 100
 pattern='^BenchmarkDispatchAudit$/^'+case+'$/^'+str(length)+'$'
 print('PROFILE',variant,flush=True)
 subprocess.run(RUN+['measure','--variant',variant,'--output',str(pair),'--dump',DUMP,'--suite','profile','--label','profile-focused','--iterations',str(n),'--pattern',pattern],check=True)
for variant in ['no-eq-reuse','no-capability-guard','short-2','no-exclusion-call']:
 pair=ROOT/('v2-'+variant)
 pattern='^BenchmarkProductionBatch$/^Fresh$/^mixed$/^100$'
 if variant=='short-2':pattern='^BenchmarkProductionBatch$/^Repeated$/^mixed$/^(5|15)$'
 print('PRODUCTION',variant,flush=True)
 subprocess.run(RUN+['measure','--variant',variant,'--output',str(pair),'--dump',DUMP,'--suite','review','--label','production-review','--iterations','20000','--pattern',pattern],check=True)
 subprocess.run(['python3','-B','docs/experiments/cardinality-work/summarize.py',str(pair/'production-review'),'run'],check=True)
 subprocess.run(['python3','-B','docs/experiments/public-production/significance.py',str(pair/'production-review')],check=True)
pair=ROOT/'v2-no-eq-reuse'
subprocess.run(RUN+['measure','--variant','no-eq-reuse','--output',str(pair),'--dump',DUMP,'--suite','profile','--label','profile-production','--iterations','100000','--pattern','^BenchmarkProductionBatch$/^Fresh$/^mixed$/^100$'],check=True)
print('FOLLOWUP COMPLETE',flush=True)
