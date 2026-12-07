import json,subprocess,time
from pathlib import Path
R=Path('/private/tmp/ruleix-release-fixed-20261208')
for phase in ['prepare','latency','memory','search']:
 (R/'state.json').write_text(json.dumps({'phase':phase,'updated_unix':time.time()})+'\n');print('START',phase,flush=True)
 subprocess.run(['python3','-u','-B',str(R/'driver.py'),phase],check=True)
 print('DONE',phase,flush=True)
(R/'state.json').write_text(json.dumps({'phase':'measurements-complete','updated_unix':time.time()})+'\n')
