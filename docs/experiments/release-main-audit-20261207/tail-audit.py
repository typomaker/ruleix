import importlib.util,sys
from pathlib import Path
R=Path('/private/tmp/ruleix-release-main-20261207');sys.argv=['driver','tail-audit']
# Load the comparison definitions without invoking its CLI dispatch.
source=(R/'driver.py').read_text();source=source[:source.index("phase=sys.argv[1];")];namespace={'__name__':'tail_audit_definitions'};exec(compile(source,str(R/'driver.py'),'exec'),namespace)
runner=namespace['runner'];pair=R/'pair';dump=namespace['REPO']/'.codex/data/production-dump.json'
names=['BenchmarkProductionBatch/Fresh/storezero/100','BenchmarkProductionBatch/Fresh/slotzero/100','BenchmarkProductionBatch/Fresh/zero/100','BenchmarkRedundantProductionMiss/activity/Width15','BenchmarkRedundantProductionMiss/slot/Width15']
runner.verify_prepared(pair);runner.measure(pair,dump,'confirm-large-tails',100000,names)
