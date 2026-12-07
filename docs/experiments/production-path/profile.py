import subprocess,sys
from pathlib import Path
phase,label,pattern=sys.argv[1:];r=Path('/private/tmp/ruleix-production-path')/phase/'pair'
subprocess.run(['python3','-B','docs/experiments/dispatch-candidates/run.py','measure','--output',str(r),'--dump',str(Path('.codex/data/production-dump.json').resolve()),'--suite','profile','--label',label,'--iterations','200000','--pattern',pattern],check=True)
