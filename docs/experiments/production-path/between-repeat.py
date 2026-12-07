import json,subprocess
from pathlib import Path
r=Path('/private/tmp/ruleix-production-path/between-final/pair')
meta=json.loads((r/'confirm/metadata.json').read_text())
subprocess.run(['python3','-B','docs/experiments/dispatch-candidates/run.py','measure','--output',str(r),'--dump',str(Path('.codex/data/production-dump.json').resolve()),'--suite','review','--label','confirm-repeat','--iterations','100000','--pattern',meta['pattern']],check=True)
for script,args in [('docs/experiments/cardinality-work/summarize.py',[str(r/'confirm-repeat'),'run']),('docs/experiments/public-production/significance.py',[str(r/'confirm-repeat')])]:subprocess.run(['python3','-B',script,*args],check=True)
