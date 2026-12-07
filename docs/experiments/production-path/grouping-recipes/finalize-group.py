import hashlib,json
from pathlib import Path
R=Path('/private/tmp/ruleix-production-path');r=R/'grouping-prefix';pair=r/'pair'
def data(label):return {(x['benchmark'],x['unit']):x for p in (pair/label).glob('run-summary*.json') for x in json.loads(p.read_text())}
def metric(label,name,unit='ns/op'):
 x=data(label)[name,unit];return f"{x['baseline']:g} -> {x['candidate']:g} {unit} ({x['delta_percent']:+.2f}%)"
checks=json.loads((r/'check-commands.json').read_text());assert checks[-1]['output']=='race.txt' and all(x['exit_code']==0 for x in checks)
confirmed=[x for p in pair.glob('confirm*/run-latency-significance.json') for x in json.loads(p.read_text())];assert not any(x['state']=='slower' for x in confirmed)
s='''
### Corrected and accepted candidate 3

Final source `grouping-prefix`, exact parent `c0f3c9db`. The intermediate
`grouping-final` full matrix flagged two contiguous posting groups; a separate
six-pair 100000-call reproduction confirmed 3385 -> 3491 ns/request (+3.13%,
p=0.004329). Tiny/15 and production Activity-miss/15 flags did not reproduce.
The paired 750000-call CPU profiles locate 100 ms of dependent linked-row
materialization in the candidate (versus about 30 ms of legacy scan work).
This identified cost was corrected, not accepted as a search regression.

The corrected helper partitions exactly two groups into opposite ends of the
existing row scratch and restores the second group's order in place. Only a
third identity creates the 640-byte ordinal table/link arrays. Both captured
partitions are carried across the transition. Original getters, filters,
group order and row order are not replayed. Three-group boundary, overlapping prefix copies, forced table
collisions, nil rows, row 127 and later oversized Local fallbacks are checked.
The subsequent `grouping-pair` long confirmation found three contiguous
groups +2.12% (p=0.041126). A separately calibrated 1000000-call profile
(~3.58 seconds CPU, not the default search iteration count) localized 50 ms
to second-prefix link conversion and 80 ms to linked-row materialization.
The final source leaves this captured prefix in row scratch until group one
is consumed, reverses/copies it with overlap-safe copy, then appends only
later linked additions. Its untimed three-contiguous linked traversal falls
85 -> 42 without changing getter traces or outputs.
The same focused profile comparison was repeated after the first correction: the new
two-group helper has 40 ms flat CPU versus 140 ms in the intermediate helper;
its linked-row construction/materialization is gone. These sampled totals
explain the corrected work, not a universal CPU-time ratio.

| Workload | Corrected long screen | Full matrix |
| --- | --- | --- |
'''
for name,title in [('BenchmarkRedundantGrouping/Groups2/Width128/contiguous','Two contiguous groups'),('BenchmarkRedundantGrouping/Groups2/Width128/interleaved','Two interleaved groups'),('BenchmarkRedundantGrouping/Groups1/Width128/interleaved','One group'),('BenchmarkRedundantGrouping/Groups128/Width128/interleaved','128 groups'),('BenchmarkRedundantGrouping/Groups128/Width128/eq-miss','128-group Eq miss'),('BenchmarkProductionBatch/Fresh/mixed/100','Production mixed/100'),('BenchmarkProductionBatch/Fresh/intersectzero/100','Production empty intersection/100')]:s+=f'| {title} | {metric("screen",name)} | {metric("controls",name)} |\n'
s+='\nFull raw exploratory flags and their longer confirmations are retained. No\nconfirmed slower search flag remains; unresolved changes do not prove equal\nlatency or a general production acceleration. Calibrated oversized fallbacks\nretain separate six-pair measurements (1000/300 calls).\n\n'
c=json.loads((r/'counter/comparison.json').read_text())
for m in ['single','two','two-contiguous','three-contiguous','unique','nil','tail','eq-miss','range-miss','late','all-nil']:
 a,b=c['baseline'][m],c['candidate'][m];s+=f"Untimed {m}: visited {a['visited']} -> {b['visited']}, identity comparisons {a['pointer']} -> {b['pointer']}; getters {a['getters']} unchanged.\n"
s+='Getter trace hashes, scalar outputs, prefixes and bool agree. Visits include\nrow classification, link materialization and in-place reversal. Hash collision\ncounts are allocation-dependent; they are not timed production counters.\n\n'
for label,title in [('cold-build','Cold Build'),('repeated-build','Repeated Build'),('retained','Retained heap')]:
 d=data(label);name=next(iter(d))[0];unit='retained-B/index' if label=='retained' else 'ns/op';s+=title+': '+metric(label,name,unit)+'.\n'
s+='\nNo new Index or pool fields; warm Typed allocations remain zero. Original-dump\ntests/examples, vet, lint and meaningful race checks pass.\n'+(r/'diff-coverage.txt').read_text().splitlines()[0]+'.\n'
p=Path('docs/production-path-experiments.md');p.write_text(p.read_text()+s)
p=Path('docs/production-path-experiment-plan.md');s=p.read_text().replace('candidate 3 is under investigation.','candidate 3 is accepted; candidate 2 follows.').replace('- [ ] Candidate 3: repeated batch grouping scans.','- [x] Candidate 3: repeated batch grouping scans; accepted corrected `grouping-prefix`.');p.write_text(s)
p=Path('redundant_grouping_benchmark_test.go');old=p.read_text();new=old.replace('// M1 Max, Go 1.27.3, P1/GOGC100; six 10000-call paired samples planned.','// M1 Max, Go 1.27.3, P1/GOGC100; six 100000-call pairs versus c0f3c9db:\n// 128 groups: '+metric('screen','BenchmarkRedundantGrouping/Groups128/Width128/interleaved')+'.\n// Misses, two-group correction and lifecycle: docs/production-path-experiments.md.');p.write_text(new)
(r/'delivered-fixtures.json').write_text(json.dumps({p.name:{'measured_sha256':hashlib.sha256(old.encode()).hexdigest(),'delivered_sha256':hashlib.sha256(new.encode()).hexdigest(),'change':'Result comments only; non-comment lines unchanged.'}},indent=2)+'\n')
summary={'candidate':'3','commit':'perf: group batch postings without repeated suffix scans','performance':'128 posting groups '+metric('screen','BenchmarkRedundantGrouping/Groups128/Width128/interleaved')+'; production mixed '+metric('screen','BenchmarkProductionBatch/Fresh/mixed/100')+'; no confirmed no-match regression.','decision':'Accept the single/two-group scratch partition plus a third-group ordinal identity table. Preserve first-appearance group and original row order, getter budgets, exact collision resolution and per-group Local fallback. The intermediate linked-list regression for two contiguous groups was reproduced, profiled and corrected before acceptance. All required checks pass.'}
(r/'summary.json').write_text(json.dumps(summary,indent=2)+'\n')
