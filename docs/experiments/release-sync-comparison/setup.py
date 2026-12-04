import hashlib,io,json,pathlib,subprocess,tarfile
root=pathlib.Path(__file__).resolve().parent
base=pathlib.Path('/tmp/ruleix-release-sync-compare');base.mkdir(exist_ok=True)
versions={'release':'a859f9d15e8ff98575d0e7ae4bb2c77fb46491c4','current':'c665d9c66eeb56e879e5886d837554dc611fba19'}
meta={'go':subprocess.check_output(['go','version'],text=True).strip(),'versions':{},'fixture_origin':'current production_shape_benchmark_test.go before benchmark functions, shared by both binaries','remote_latest_tag':'v0.10.1; peeled ref verified with git ls-remote --tags origin; GitHub releases API is unavailable without authentication'}
for name,revision in versions.items():
 source=base/'sources'/name;source.mkdir(parents=True,exist_ok=True)
 data=subprocess.check_output(['git','archive',revision])
 with tarfile.open(fileobj=io.BytesIO(data))as archive:archive.extractall(source,filter='data')
 harness=base/'harness'/name;harness.mkdir(parents=True,exist_ok=True)
 for p in (root/'harness').glob('*.go.txt'):
  if p.name in ['current_test.go.txt','release_test.go.txt']and p.name!=name+'_test.go.txt':continue
  target=harness/('backend_test.go'if p.name in ['current_test.go.txt','release_test.go.txt']else p.name.removesuffix('.txt'))
  target.write_bytes(p.read_bytes())
 subprocess.run(['gofmt','-w',*[str(p)for p in harness.glob('*.go')]],check=True)
 (harness/'go.mod').write_text('module ruleixcomparison\n\ngo 1.24.0\n\nrequire github.com/typomaker/ruleix v0.0.0\n\nreplace github.com/typomaker/ruleix => '+str(source)+'\n')
 (harness/'go.sum').write_bytes((source/'go.sum').read_bytes())
 subprocess.run(['go','mod','tidy'],cwd=harness,check=True)
 meta['versions'][name]={'revision':revision,'source':str(source),'harness':str(harness),'build_command':['go','test','-c','-o',str(base/(name+'.test'))],'harness_hashes':{p.name:hashlib.sha256(p.read_bytes()).hexdigest()for p in harness.iterdir()if p.is_file()},'module_graph':subprocess.check_output(['go','list','-m','all'],cwd=harness,text=True).splitlines()}
 frozen=root/('executed-'+name);frozen.mkdir(exist_ok=True)
 for p in harness.iterdir():
  if p.is_file():(frozen/(p.name+'.txt')).write_bytes(p.read_bytes())
(base/'metadata.json').write_text(json.dumps(meta,indent=2)+'\n');(root/'metadata.json').write_text(json.dumps(meta,indent=2)+'\n')
print('Prepared both immutable source trees and shared harnesses')
