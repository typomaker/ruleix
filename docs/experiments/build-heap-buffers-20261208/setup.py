import json,pathlib,subprocess,shutil,sys
ROOT=pathlib.Path('/private/tmp/ruleix-build-heap-experiments-20261208');REPO=pathlib.Path('/Users/albertsultanov/Project/ruleix');label=sys.argv[1];r=ROOT/label;r.mkdir();base=subprocess.check_output(['git','rev-parse','HEAD'],cwd=REPO,text=True).strip();config={'baseline':base,'candidate_origin':base,'harness':'5dd2ad0b45f78f53758dc7a6a6e090e2b24dc79d','patch_files':sys.argv[2:]};(r/'request.json').write_text(json.dumps(config)+'\n');patch=r/'patch';patch.mkdir()
for n in config['patch_files']:shutil.copyfile(REPO/n,patch/n)
old=pathlib.Path('/private/tmp/ruleix-release-fixed-20261208')
for n in ['lifecycle_probe_test.go','redundant_production_miss_test.go','boundary_audit_test.go','latency_probe_test.go']:shutil.copyfile(old/n,r/n)
shutil.copyfile(pathlib.Path('/private/tmp/ruleix-build-heap-audit-20261208/build_profile_test.go'),r/'build_profile_test.go')
s=(old/'driver.py').read_text();s=s.replace("R=Path('/private/tmp/ruleix-release-fixed-20261208')",'R=Path('+repr(str(r))+')');s=s.replace("BASE='a859f9d15e8ff98575d0e7ae4bb2c77fb46491c4';MAIN='5dd2ad0b45f78f53758dc7a6a6e090e2b24dc79d'",'BASE='+repr(base)+';MAIN='+repr(base));s=s.replace('runner.BASELINE=BASE;runner.CANDIDATE=MAIN;runner.HARNESS=MAIN',"runner.BASELINE=BASE;runner.CANDIDATE=MAIN;runner.HARNESS='5dd2ad0b45f78f53758dc7a6a6e090e2b24dc79d'")
s=s.replace("'boundary_audit_test.go','latency_probe_test.go']","'boundary_audit_test.go','latency_probe_test.go','build_profile_test.go']")
s=s.replace("  for name in extra_names:(directory/name).write_bytes((R/name).read_bytes())","  for name in extra_names:(directory/name).write_bytes((R/name).read_bytes())\n  if directory.name=='candidate-src':\n   for name in json.loads((R/'request.json').read_text())['patch_files']:(directory/name).write_bytes((R/'patch'/name).read_bytes())")
s=s.replace('candidate=MAIN,harness=MAIN)','candidate=MAIN,harness=runner.HARNESS)')
s=s.replace(" p.write_text(json.dumps(meta)+'\\n')", " for v in ['baseline','candidate']:meta[v]['production_sha256']={p.name:hashlib.sha256(p.read_bytes()).hexdigest() for p in (pair/(v+'-src')).glob('*.go') if not p.name.endswith('_test.go')}\n meta['candidate_patch']=json.loads((R/'request.json').read_text())['patch_files'];meta['candidate_origin_is_not_unmodified_source']=True\n p.write_text(json.dumps(meta)+'\\n')")
s=s.replace("else:raise SystemExit(phase)",'''elif phase=='profile':
 env=runner.environment(dump);directory=R/'profiles';directory.mkdir();records=[]
 with open('/private/tmp/ruleix-benchmark.lock','a') as lock:
  fcntl.flock(lock,fcntl.LOCK_EX|fcntl.LOCK_NB)
  for mode in ['cold','clean-rebuild']:
   for variant in ['baseline','candidate']:
    d=directory/(mode+'-'+variant);d.mkdir();cmd=[str(pair/(variant+'.test')),'-test.run=^TestBuildHeapAudit$','-test.v','-test.count=1','-test.memprofilerate=1'];records.append(runner.public.run(cmd,d/'profile-run.txt',dict(env,RULEIX_HEAP_AUDIT_MODE=mode,RULEIX_HEAP_AUDIT_DIR=str(d))))
    for metric in ['alloc_space','inuse_space']:
     records.append(runner.public.run(['go','tool','pprof','-top','-nodecount=40','-nodefraction=0','-unit=bytes','-sample_index='+metric,'-base='+str(d/'before.mem'),'-focus=github.com/typomaker/ruleix.*buildIndex',str(pair/(variant+'.test')),str(d/'after.mem')],d/(metric+'-top.txt'),env))
 (directory/'commands.json').write_text(json.dumps(records)+'\\n')
else:raise SystemExit(phase)''')
(r/'driver.py').write_text(s)
w=(old/'workflow.py').read_text().replace("R=Path('/private/tmp/ruleix-release-fixed-20261208')",'R=Path('+repr(str(r))+')').replace("['prepare','latency','memory','search']","['prepare','latency','memory','profile','search']");(r/'workflow.py').write_text(w)
print('Prepared declared candidate',label,'against',base)
