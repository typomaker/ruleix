import json,subprocess,time
from pathlib import Path
R=Path('/private/tmp/ruleix-release-main-audit-20261207')
for phase in ['prepare','measure']:
 print('START',phase,flush=True);(R/'state.json').write_text(json.dumps({'phase':phase,'updated_unix':time.time()})+'\n')
 subprocess.run(['python3','-u','-B',str(R/'driver.py'),phase],check=True)
 if phase=='prepare':
  old=json.loads(Path('/private/tmp/ruleix-release-main-20261207/pair/prepared.json').read_text());new=json.loads((R/'pair/prepared.json').read_text())
  for v in ['baseline','candidate']:assert new[v]['production_sha256']==old[v]['production_sha256']
 print('DONE',phase,flush=True)
(R/'state.json').write_text(json.dumps({'phase':'complete','updated_unix':time.time()})+'\n')
