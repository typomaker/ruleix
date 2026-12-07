import json,subprocess,time
from pathlib import Path
R=Path('/private/tmp/ruleix-miss-cause-20261208')
for script in ['parent-confirm.py','tail-confirm.py','final-assembly.py','checks.py']:
 (R/'post-state.json').write_text(json.dumps({'phase':script,'time':time.time()})+'\n');print('START',script,flush=True)
 subprocess.run(['python3','-u','-B',str(R/script)],check=True)
 print('DONE',script,flush=True)
(R/'post-state.json').write_text(json.dumps({'phase':'complete','time':time.time()})+'\n')
