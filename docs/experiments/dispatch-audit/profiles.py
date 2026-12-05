import json,os,subprocess
from pathlib import Path
import argparse
parser=argparse.ArgumentParser(description='Inspect paired synthetic profiles without nonexistent phase tags')
parser.add_argument('output',type=Path)
args=parser.parse_args()
root=args.output.resolve()
env=dict(os.environ,GOMAXPROCS='1',GOGC='100')
for pair in sorted(root.glob('v2-*')):
 directory=pair/'profile-focused'
 if not directory.exists():continue
 for variant in ['baseline','candidate']:
  for name,flags,extension in [('cpu-unfiltered',['-top','-nodecount=35'],'cpu'),('mem-search',['-top','-nodecount=30','-alloc_objects','-focus=searchBatch|searchShortBatch'],'mem')]:
   command=['go','tool','pprof',*flags,str(pair/(variant+'.test')),str(directory/(variant+'.'+extension))]
   p=subprocess.run(command,env=env,text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
   (directory/(variant+'-'+name+'.txt')).write_text(p.stdout)
   if p.returncode:raise RuntimeError(p.stdout)
  for name,expression in [('eq-loop','applyBatchMasks'),('append-loop','searchBatchGroup')]:
   if (name=='eq-loop' and pair.name not in ['v2-no-eq-reuse','v2-no-boundary-reuse']) or (name=='append-loop' and pair.name!='v2-no-exclusion-call'):continue
   command=['go','tool','pprof','-list='+expression,str(pair/(variant+'.test')),str(directory/(variant+'.cpu'))]
   p=subprocess.run(command,env=env,text=True,stdout=subprocess.PIPE,stderr=subprocess.STDOUT)
   (directory/(variant+'-'+name+'.txt')).write_text(p.stdout)
print('PROFILE ANALYSIS COMPLETE',flush=True)
