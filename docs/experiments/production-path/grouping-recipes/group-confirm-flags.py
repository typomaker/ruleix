import subprocess
subprocess.run(['python3','-B','/private/tmp/ruleix-production-path/measure.py','grouping-final','confirm-flags','100000','BenchmarkProductionBatch/Repeated/tiny/15','BenchmarkRedundantGrouping/Groups2/Width128/contiguous','BenchmarkRedundantProductionMiss/activity/Width15'],check=True)
