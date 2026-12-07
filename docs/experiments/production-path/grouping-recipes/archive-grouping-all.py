import fcntl,shutil,subprocess
from pathlib import Path
R=Path('/private/tmp/ruleix-production-path');dest=Path('docs/experiments/production-path')
for pid,script in [(20615,'workflow-asymmetric.py'),(24830,'after-asymmetric.py')]:
 p=subprocess.run(['ps','-p',str(pid),'-o','command='],stdout=subprocess.PIPE,text=True)
 assert str(R/script) not in p.stdout,('Wait for live workflow before archiving',pid)
with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
 fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
 for phase,name in [('grouping-asymmetric','asymmetric-workflow.txt'),('grouping-asymmetric-clean','after-asymmetric-workflow.txt')]:
  log=R/name
  if log.exists():shutil.copyfile(log,R/phase/('driver-'+name))
 for r in sorted(R.glob('grouping-*')):
  if not r.is_dir():continue
  subprocess.run(['python3','-B',str(R/'archive.py'),r.name],check=True)
 recipes=dest/'grouping-recipes';recipes.mkdir(exist_ok=True)
 shared={'prepare.py','measure.py','controls.py','confirm-current.py','repeat-current.py','verify-resource-gates.py','resource-evidence.py','run-observed.py','check.py','check-correctness.py','finalize-group-current.py','archive.py','profile-first-local.py','rank_dp.py'}
 for p in R.glob('*.py'):
  if p.name not in shared and not any(x in p.name for x in ['group','crossover','asymmetric','collision']):continue
  assert len(p.read_text().splitlines())<=500,p
  shutil.copyfile(p,recipes/p.name)
 for name in ['tests.txt','lint.txt','lint-clean.txt']:
  p=R/'group-asymmetric-preflight'/name
  if p.exists():shutil.copyfile(p,recipes/('preflight-'+name))
 print('Archived every grouping phase and current reproduction recipes; private dump and binaries excluded',flush=True)
