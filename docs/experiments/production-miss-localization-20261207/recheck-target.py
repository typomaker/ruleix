from pathlib import Path
R=Path('/private/tmp/ruleix-release-main-20261207');s=(R/'driver.py').read_text();s=s[:s.index('phase=sys.argv[1];')];ns={'__name__':'localization_target'};exec(compile(s,str(R/'driver.py'),'exec'),ns)
r=ns['runner']; names=[f'BenchmarkProductionBatch/Repeated/{m}/{w}' for m,w in [('zero',1),('zero',5),('zero',15),('storezero',1),('slotzero',5)]]
r.verify_prepared(R/'pair');r.measure(R/'pair',ns['REPO']/'.codex/data/production-dump.json','localization-target-repeat',500000,names)
