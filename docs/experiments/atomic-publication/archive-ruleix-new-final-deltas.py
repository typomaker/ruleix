import pathlib,subprocess,json,difflib,shutil
base=pathlib.Path('/tmp/ruleix-atomic-trial');out=pathlib.Path('docs/experiments/atomic-publication/source-deltas');cache={}
versions=['borrowvalues','flatids','batchfilter','boundaryunion','blockunion','denseunion','finaltrial','flatfinal','finalmemory','flatmemory']
for version in versions:
 parent='0997375e89683d20a1ae2f3af2fae313cbeb710f'if version in ['flatfinal','flatmemory']else'2ecdac39df57731b583761e99db475b2c22e7191'
 if parent not in cache:
  old={}
  for line in subprocess.check_output(['git','ls-tree',parent],text=True).splitlines():
   meta,name=line.split('\t',1)
   if meta.split()[1]=='blob'and(name.endswith('.go')or name in ['go.mod','go.sum']):old[name]=subprocess.check_output(['git','show',parent+':'+name],text=True)
  cache[parent]=old
 old=cache[parent];source=base/'sources'/version;current={p.name:p.read_text()for p in source.iterdir()if p.is_file()and(p.name.endswith('.go')or p.name in ['go.mod','go.sum'])};d=out/version
 if d.exists():shutil.rmtree(d)
 d.mkdir();changed=[]
 for name in sorted(set(old)|set(current)):
  before,after=old.get(name,''),current.get(name,'')
  if before==after:continue
  patch=''.join(difflib.unified_diff(before.splitlines(True),after.splitlines(True),fromfile='a/'+name if name in old else'/dev/null',tofile='b/'+name if name in current else'/dev/null',n=0))
  assert len(patch.splitlines())<=500,(version,name)
  (d/(name+'.patch')).write_text(patch);changed.append(name)
 manifest={'parent':parent,'version':version,'files':changed,'apply':'git apply --unidiff-zero <patch>','note':'Full root Go/module inventory and bytes are validated against the frozen source manifest.'}
 (d/'manifest.json').write_text(json.dumps(manifest,indent=2)+'\n');print(version,len(changed),'deltas')
