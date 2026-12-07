import json,subprocess,time
from pathlib import Path
R=Path('/private/tmp/ruleix-production-path');r=R/'grouping-pair'
while not (r/'pair/retained/run-latency-significance.json').exists():
 time.sleep(5)
 # Stop if the measurement workflow exited before producing the last artifact.
 out=(r/'workflow.txt').read_text()
 if 'Traceback' in out:raise SystemExit('Measurement workflow failed; inspect workflow.txt')
for script,args in [('inspect-group-phase.py',['grouping-pair']),('confirm-phase.py',['grouping-pair']),('check.py',['grouping-pair'])]:
 subprocess.run(['python3','-B',str(R/script),*args],check=True)
