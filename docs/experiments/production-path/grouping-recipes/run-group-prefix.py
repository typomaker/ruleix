import subprocess
root='/private/tmp/ruleix-production-path/'
def run(script,*args):subprocess.run(['python3','-B',root+script,*args],check=True)
run('counter-group.py','grouping-pair','counter-prefix-common')
run('counter-group.py','grouping-prefix')
names=['BenchmarkRedundantGrouping/Groups2/Width128/contiguous','BenchmarkRedundantGrouping/Groups2/Width128/interleaved','BenchmarkRedundantGrouping/Groups1/Width128/interleaved','BenchmarkRedundantGrouping/Groups128/Width128/interleaved','BenchmarkRedundantGrouping/Groups128/Width128/eq-miss','BenchmarkProductionBatch/Fresh/mixed/100','BenchmarkProductionBatch/Fresh/intersectzero/100']
for g in [3]:
 for w in [16,128]:
  for mode in ['interleaved','contiguous']:names.append(f'BenchmarkRedundantGrouping/Groups{g}/Width{w}/{mode}')
run('measure.py','grouping-prefix','screen','100000',*names)
run('profile.py','grouping-prefix','profile-three','^BenchmarkRedundantGrouping$/^Groups3$/^Width128$/^contiguous$','1000000')
run('controls.py','grouping-prefix')
