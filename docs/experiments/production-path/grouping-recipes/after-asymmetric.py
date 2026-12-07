import json,subprocess,time
from pathlib import Path
R=Path('/private/tmp/ruleix-production-path');phase='grouping-asymmetric-clean';r=R/phase
pid=20615
expected=subprocess.check_output(['ps','-p',str(pid),'-o','lstart=,command='],text=True).strip()
assert expected.endswith('/private/tmp/ruleix-production-path/workflow-asymmetric.py'),expected
print('Waiting for exact live workflow',pid,expected,flush=True)
while True:
 p=subprocess.run(['ps','-p',str(pid),'-o','lstart=,command='],stdout=subprocess.PIPE,text=True)
 if p.returncode or p.stdout.strip()!=expected:break
 time.sleep(2)
# A missing child alone is insufficient: require every original terminal artifact.
for label in ['controls','group-fallback-short','group-fallback-wide','cold-build','repeated-build','retained','confirm-combined']:
 assert (r/'pair'/label/'run-latency-significance.json').is_file(),label
collision=R/(phase+'-collision')/'pair/confirm/run-latency-significance.json'
assert collision.is_file(),'Collision workflow did not finish'
def run(script,*args):
 print('START',script,flush=True)
 subprocess.run(['python3','-u','-B',str(R/script),*args],check=True)
 print('DONE',script,flush=True)
run('counter-asymmetric-boundary.py',phase)
combined=r/'pair/confirm-combined/run-latency-significance.json'
flags=[x for x in json.loads(combined.read_text()) if x['state']=='slower']
if flags:run('repeat-current.py',phase)
flags=[x for x in json.loads(combined.read_text()) if x['state']=='slower']
cflags=[x for x in json.loads(collision.read_text()) if x['state']=='slower']
(r/'after-gates.json').write_text(json.dumps({'primary_flags':flags,'collision_flags':cflags},indent=2)+'\n')
if flags or cflags:
 print('UNRESOLVED GATES',json.dumps({'primary':flags,'collision':cflags}),flush=True)
 raise SystemExit(2)
run('check.py',phase)
print('ACCEPTANCE CHECKS FINISHED; manual final evidence review and safe commit remain',flush=True)
