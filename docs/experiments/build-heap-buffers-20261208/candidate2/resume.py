import json,time
from pathlib import Path
R=Path('/private/tmp/ruleix-build-heap-experiments-20261208/candidate2');s=(R/'driver.py').read_text();ns={'__name__':'resume_definitions'};exec(compile(s[:s.index('from types import SimpleNamespace')],str(R/'driver.py'),'exec'),ns);r=ns['runner'];pair=R/'pair';dump=ns['REPO']/'.codex/data/production-dump.json';r.verify_prepared(pair);plan=json.loads((pair/'iteration-plan.json').read_text())['search'];keys=list(plan);failed=keys.index('20000');replay=keys[failed-1:];moved=[]
for count in replay:
 label='search-'+count;p=pair/label
 if p.exists():
  dest=pair/('interrupted-'+label);assert not dest.exists();p.rename(dest);moved.append({'original':label,'saved':dest.name})
(R/'resume-selection.json').write_text(json.dumps({'reason':'Detected foreign Go process has exited. Its start time is unavailable; exclude the immediately previous whole interleaved group plus the partial group, and retain every raw sample. Replay original fixed counts/order, no recalibration.','replay_counts':replay,'moved':moved})+'\n')
for count in replay:
 r.measure(pair,dump,'search-'+count,int(count),plan[count]);d=pair/('search-'+count);assert (d/'baseline-digest.json.boundary.json').read_bytes()==(d/'candidate-digest.json.boundary.json').read_bytes()
(R/'state.json').write_text(json.dumps({'phase':'measurements-complete','updated_unix':time.time()})+'\n');print('Resumed matrix complete',flush=True)
