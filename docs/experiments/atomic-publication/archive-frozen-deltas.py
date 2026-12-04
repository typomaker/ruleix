import pathlib,subprocess,json,difflib,shutil
base=pathlib.Path('/tmp/ruleix-atomic-trial');out=pathlib.Path('docs/experiments/atomic-publication/source-deltas');out.mkdir(exist_ok=True)
parent='88990cd75c3fc0f39869c62793926209a95af29c'
listing=subprocess.check_output(['git','ls-tree',parent],text=True).splitlines();blobs={}
for line in listing:
 meta,name=line.split('\t',1)
 if meta.split()[1]=='blob' and(name.endswith('.go')or name in ['go.mod','go.sum']):blobs[name]=meta.split()[2]
proc=subprocess.Popen(['git','cat-file','--batch'],stdin=subprocess.PIPE,stdout=subprocess.PIPE)
old={}
for n,h in blobs.items():
 proc.stdin.write((h+'\n').encode());proc.stdin.flush();head=proc.stdout.readline().split();raw=proc.stdout.read(int(head[2]));assert proc.stdout.read(1)==b'\n';old[n]=raw.decode()
proc.stdin.close();proc.wait()
for version in ['offsetpointer','offsetlayout','offsetsmall','directunique','recordunique','smallrecord','materializationcontrol','inlinepages','adaptiveoffsets','coldsource']:
 source=base/'sources'/version
 if not source.exists():continue
 d=out/version
 if d.exists():shutil.rmtree(d)
 d.mkdir()
 changed=[]
 for p in sorted(source.iterdir()):
  if not p.is_file()or not(p.name.endswith(".go")or p.name in ["go.mod","go.sum"]):continue
  previous=old.get(p.name,'');current=p.read_text()
  if current==previous:continue
  patch=''.join(difflib.unified_diff(previous.splitlines(True),current.splitlines(True),fromfile='a/'+p.name if p.name in old else '/dev/null',tofile='b/'+p.name,n=0))
  assert len(patch.splitlines())<=500,(version,p.name,len(patch.splitlines()))
  (d/(p.name+'.patch')).write_text(patch);changed.append(p.name)
 (d/'manifest.json').write_text(json.dumps(dict(parent=parent,version=version,files=changed,apply='git apply --unidiff-zero <patch>',note='Apply every patch to a clean parent tree. Full file hashes are in the version source manifest.'),indent=2)+'\n')
 print(version,len(changed),'source deltas')
