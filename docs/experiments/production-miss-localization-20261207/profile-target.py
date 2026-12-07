from pathlib import Path
R=Path('/private/tmp/ruleix-release-main-20261207');s=(R/'driver.py').read_text();s=s[:s.index('phase=sys.argv[1];')];ns={'__name__':'localization_profile'};exec(compile(s,str(R/'driver.py'),'exec'),ns)
r=ns['runner'];dump=ns['REPO']/'.codex/data/production-dump.json'
for width in [1,5]:
 label='localization-profile-zero'+str(width);name='BenchmarkProductionBatch/Repeated/zero/'+str(width)
 r.profile(R/'pair',dump,label,5000000,name)
 import subprocess
 for v in ['baseline','candidate']:
  d=R/'pair'/label
  r.public.run(['go','tool','pprof','-top','-nodecount=35','-tagfocus=phase=search',str(R/'pair'/(v+'.test')),str(d/(v+'.cpu'))],d/(v+'-search-cpu.txt'),r.environment(dump))
