import hashlib,json,subprocess,sys
from pathlib import Path
root=Path(sys.argv[1]).resolve()
root.mkdir()
snapshot=root/'snapshot';snapshot.mkdir()
files={}
for path in Path('.').glob('*.go'):
 if path.name.endswith('_test.go'):continue
 data=path.read_bytes();(snapshot/path.name).write_bytes(data);files[path.name]=hashlib.sha256(data).hexdigest()
identity={'parent':subprocess.check_output(['git','rev-parse','HEAD'],text=True).strip(),'production_sha256':files}
(snapshot/'identity.json').write_text(json.dumps(identity,indent=2)+'\n')
print(identity['parent'])
