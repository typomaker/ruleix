import json,subprocess,sys
from pathlib import Path
r=Path('/private/tmp/ruleix-production-path')/sys.argv[1]
src=r/'pair/candidate-src'
if src.exists():
 fixture={f.name:f.read_text() for f in src.glob('*_test.go')}
 (r/'harness-source.json').write_text(json.dumps(fixture)+'\n')
subprocess.run(['python3','-B','docs/experiments/dispatch-candidates/archive.py',str(r),'docs/experiments/production-path/'+r.name],check=True)
