import hashlib,json,pathlib,subprocess,sys
root=pathlib.Path(__file__).resolve().parent;base=pathlib.Path('/tmp/ruleix-release-sync-compare')
meta=json.loads((root/'metadata.json').read_text())
for version,info in meta['versions'].items():
 subprocess.run(['go','mod','verify'],cwd=info['harness'],check=True)
 subprocess.run(info['build_command'],cwd=info['harness'],check=True)
 info['binary_sha256']=hashlib.sha256((base/(version+'.test')).read_bytes()).hexdigest()
 info['dependency_verification']='go mod verify: all modules verified'
 if '--race' in sys.argv:
  target=base/(version+'-race.test')
  subprocess.run(['go','test','-race','-c','-o',str(target)],cwd=info['harness'],check=True)
  info['race_binary_sha256']=hashlib.sha256(target.read_bytes()).hexdigest()
(root/'metadata.json').write_text(json.dumps(meta,indent=2)+'\n');(base/'metadata.json').write_text(json.dumps(meta,indent=2)+'\n')
print('Built comparison binaries and recorded their hashes')
