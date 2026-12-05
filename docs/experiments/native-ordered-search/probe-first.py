import subprocess,os
from pathlib import Path
r=Path(__file__).parent;env={**os.environ,'GOMAXPROCS':'1'}
for i,v in enumerate(['before','first','first','before','before','first']):
 print(i,v,flush=True)
 with (r/f'probe-{i}-{v}.txt').open('w') as f:subprocess.run([str(r/(v+'.test')),'-test.run=^$','-test.bench=^BenchmarkOrderedSmall$/CompareBy=(true|false)/Slots=(1|8)/Search$','-test.benchtime=300ms','-test.benchmem'],stdout=f,stderr=subprocess.STDOUT,env=env,check=True)
for v in ['before','first']:
 with (r/f'probe-profile-{v}.txt').open('w') as f:subprocess.run([str(r/(v+'.test')),'-test.run=^$','-test.bench=^BenchmarkOrderedSmall$/CompareBy=true/Slots=8/Search$','-test.benchtime=2s','-test.cpuprofile='+str(r/f'probe-{v}.cpu.pb.gz'),'-test.memprofile='+str(r/f'probe-{v}.mem.pb.gz')],stdout=f,stderr=subprocess.STDOUT,env=env,check=True)
