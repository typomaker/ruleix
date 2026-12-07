import json,os,subprocess,time
from pathlib import Path
R=Path(os.environ.get('RULEIX_COMPARISON_DIR','/private/tmp/ruleix-release-main-20261207'))
for phase in ['memory','search']:
 (R/'state.json').write_text(json.dumps({'phase':phase,'updated_unix':time.time(),'scope':'Fixed comparison only; no optimization, profiles, automatic corrective experiments or old goal resumption.'},indent=2)+'\n')
 print('START',phase,flush=True)
 subprocess.run(['python3','-u','-B',str(R/'driver.py'),phase],check=True)
 print('DONE',phase,flush=True)
(R/'state.json').write_text(json.dumps({'phase':'measurements-complete','updated_unix':time.time()},indent=2)+'\n')
