import subprocess
root='/private/tmp/ruleix-production-path/'
subprocess.run(['python3','-B',root+'counter-group.py','grouping-final'],check=True)
subprocess.run(['python3','-B',root+'controls.py','grouping-final'],check=True)
subprocess.run(['python3','-B',root+'measure.py','grouping-final','confirm','100000','BenchmarkRedundantGrouping/Groups1/Width128/interleaved','BenchmarkRedundantGrouping/Groups2/Width128/interleaved','BenchmarkRedundantGrouping/Groups128/Width128/interleaved','BenchmarkRedundantGrouping/Groups128/Width128/eq-miss','BenchmarkRedundantGrouping/Groups128/Width128/range-miss','BenchmarkProductionBatch/Fresh/mixed/100','BenchmarkProductionBatch/Fresh/intersectzero/100'],check=True)
subprocess.run(['python3','-B',root+'check.py','grouping-final'],check=True)
