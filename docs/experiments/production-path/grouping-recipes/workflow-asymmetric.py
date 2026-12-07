import subprocess
from pathlib import Path
R=Path('/private/tmp/ruleix-production-path')
for script,args in [('prepare.py',['grouping-asymmetric-clean']),('screen-asymmetric.py',[]),('controls.py',['grouping-asymmetric-clean']),('confirm-current.py',['grouping-asymmetric-clean']),('collision-after.py',['grouping-asymmetric-clean'])]:
 print('START',script,flush=True)
 subprocess.run(['python3','-u','-B',str(R/script),*args],check=True)
 print('DONE',script,flush=True)
