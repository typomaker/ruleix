import pathlib,subprocess,tempfile,os,hashlib,json
base=pathlib.Path('/tmp/ruleix-atomic-trial');deltas=pathlib.Path('docs/experiments/atomic-publication/source-deltas');rows=[]
for d in sorted(deltas.iterdir()):
 manifest=json.loads((d/'manifest.json').read_text());source=base/'sources'/d.name
 fd,index=tempfile.mkstemp();os.close(fd);os.unlink(index);env=dict(os.environ,GIT_INDEX_FILE=index)
 try:
  subprocess.run(['git','read-tree',manifest['parent']],env=env,check=True)
  patches=sorted(d.glob('*.patch'))
  subprocess.run(['git','apply','--cached','--unidiff-zero','--whitespace=error',*[str(p)for p in patches]],env=env,check=True)
  for n in manifest['files']:
   data=subprocess.check_output(['git','show',':'+n],env=env)
   assert data==(source/n).read_bytes(),(d.name,n)
  actual={n for n in subprocess.check_output(['git','ls-files'],env=env,text=True).splitlines()if '/'not in n and(n.endswith('.go')or n in ['go.mod','go.sum'])}
  expected={p.name for p in source.iterdir()if p.is_file()and(p.name.endswith('.go')or p.name in ['go.mod','go.sum'])}
  assert actual==expected,(d.name,'inventory',actual^expected)
  for n in expected:
   assert subprocess.check_output(['git','show',':'+n],env=env)==(source/n).read_bytes(),(d.name,n)
  rows.append(dict(version=d.name,files=len(patches),exact_source_match=True,full_inventory_verified=True))
 finally:os.unlink(index)
pathlib.Path('docs/experiments/atomic-publication/source-delta-validation.json').write_text(json.dumps(rows,indent=2)+'\n')
print('All',len(rows),'frozen source deltas apply cleanly and match the archived source exactly')
