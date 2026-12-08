import json,subprocess,time
from pathlib import Path
R=Path('/private/tmp/ruleix-build-heap-experiments-20261208/candidate1-fused-final')
for phase in ['prepare','latency','memory','profile','search']:
 (R/'state.json').write_text(json.dumps({'phase':phase,'updated_unix':time.time()})+'\n');print('START',phase,flush=True)
 subprocess.run(['python3','-u','-B',str(R/'driver.py'),phase],check=True)
 print('DONE',phase,flush=True)
(R/'state.json').write_text(json.dumps({'phase':'measurements-complete','updated_unix':time.time()})+'\n')
