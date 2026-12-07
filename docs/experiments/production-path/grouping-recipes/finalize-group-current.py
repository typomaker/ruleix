import hashlib,json,sys
from pathlib import Path
R=Path('/private/tmp/ruleix-production-path');phase=sys.argv[1];r=R/phase;pair=r/'pair'
def data(label):return {(x['benchmark'],x['unit']):x for p in (pair/label).glob('run-summary*.json') for x in json.loads(p.read_text())}
def metric(label,name,unit='ns/op'):
 x=data(label)[name,unit];return f"{x['baseline']:g} -> {x['candidate']:g} {unit} ({x['delta_percent']:+.2f}%)"
resources=json.loads((r/'resource-gates.json').read_text());assert not resources['flags']
checks=json.loads((r/'check-commands.json').read_text());assert checks[-1]['output']=='race.txt' and all(x['exit_code']==0 for x in checks)
confirmed=json.loads((pair/'confirm-combined/run-latency-significance.json').read_text());assert not any(x['state']=='slower' for x in confirmed)
collision_pair=R/(phase+'-collision')/'pair'
collision_sig=json.loads((collision_pair/'confirm/run-latency-significance.json').read_text())
assert not any(x['state']=='slower' for x in collision_sig)
covered={(x['benchmark'],x['unit']) for x in confirmed}
for p in [pair/'controls/run-latency-significance.json',*pair.glob('group-fallback-*/run-latency-significance.json')]:
 assert all(x['state']!='slower' or (x['benchmark'],x['unit']) in covered for x in json.loads(p.read_text()))
for label in ['controls','confirm-combined']:
 for x in data(label).values():
  if x['unit'] in ['B/op','allocs/op'] and x['baseline']==0:assert x['candidate']==0,x
s=f'''\n## Accepted candidate 3: bounded stable grouping\n
Final phase `{phase}`, exact parent `c0f3c9db`. All unsuccessful layouts,
reproductions, paired profiles and corrections remain in
[the grouping investigation](production-grouping-investigation.md).
The caller scans leading nil postings once and returns immediately for an empty
chunk. It supplies the first known posting to the non-generic helper. A single
group avoids the outer scan. For mixed low-diversity chunks, the helper completes
the first group and returns its negated size; the caller consumes it once before
the parent's remaining-group loop. Prefix marks are written during capture and
suffix marks are assigned during collection, replacing a whole-buffer clear.
Prefix nil marks are never relevant. Other groups retain bool marks and the
parent's fused grouping/filter loop. Chunks of at least
64 rows enter hash arrangement only after four distinct prefix postings or
sixteen distinct spread samples;
hash bits skip unnecessary probe comparisons but collisions still compare
pointers. Two reused prefix buckets or four reused spread buckets keep the
ordinary loop, avoiding the reproduced dense-collision table cost. Conservative probe
failure preserves that path. The helper returns its captured posting with a
negative first-group size; assembly confirms the caller no longer saves its old
reference across preparation. The overall frame did not shrink, and no such
memory improvement is claimed.

The non-generic helper compacts posting representatives in already processed
scratch slots and arranges each group's rows in original order. After hashing,
its table bytes become group ends. Each first row temporarily carries its end
above eight low ordinal bits; the caller clears the tag before passing rows to
filters. This preserves bool marks and avoids new pool fields or generic Index
dictionary entries. All-empty chunks return without a second scan. Getter and
filter order, destination prefixes, duplicates, output order and bool agree with
the independent scalar oracle. The source group still independently checks its
cardinality and keeps Local fallback when later postings exceed 64 IDs.

| Workload | Full matrix | Calibrated confirmation |
| --- | --- | --- |
'''
for name,title in [('BenchmarkRedundantGrouping/Groups1/Width128/interleaved','One group'),('BenchmarkRedundantGrouping/Groups2/Width128/contiguous','Two contiguous groups'),('BenchmarkRedundantGrouping/Groups15/Width64/interleaved','15 groups at hash boundary'),('BenchmarkRedundantGrouping/Groups16/Width63/interleaved','16 groups below hash boundary'),('BenchmarkRedundantGrouping/Groups128/Width128/interleaved','128 groups'),('BenchmarkRedundantGrouping/Groups128/Width128/eq-miss','128-group Eq miss'),('BenchmarkProductionBatch/Fresh/mixed/100','Production mixed/100'),('BenchmarkProductionBatch/Fresh/intersectzero/100','Production empty intersection/100')]:
 s+=f'| {title} | {metric("controls",name)} | {metric("confirm-combined",name)} |\n'
collision_data={(x['benchmark'],x['unit']):x for p in (collision_pair/'confirm').glob('run-summary*.json') for x in json.loads(p.read_text())}
s+='\nSupplemental collision control: 65920 rows, 384 IDs, 32768 distinct two-ID postings; setup chooses matched collision structures rather than identical query keys across allocations. Both variants use identical fixture code and public timed Search. Six 100000-call pairs produce no slower flag for any of the eight cases. Primary production fixtures remain separate and byte-identical.\n\n'
for mode in ['empty','hit']:
 name='BenchmarkRedundantGroupingCollision/Width128/colliding/'+mode
 x=collision_data[name,'ns/op'];s+=f"Colliding/128/{mode}: {x['baseline']:g} -> {x['candidate']:g} ns/op ({x['delta_percent']:+.2f}%, unresolved).\n"
s+='The before/after CPU profiles and admission rationale are recorded in the grouping investigation.\n'
s+='\nAll broad-screen slower flags receive longer paired confirmation. The combined\nconfirmation joins disjoint calibrated case partitions, preserving each metric\nand every original sample in its recorded partition. The short 100 ns anchor-miss\ncase uses 24 fixed independent process pairs at two million calls (~200 ms);\nits earlier 10 ms pooled signal remains archived and explicitly reconciled in\nthe investigation. Other metrics retain six or twelve paired samples. No\nconfirmed slower search flag remains in the adequately timed evidence; this\ndoes not prove equal latency or universal production acceleration. Original\nexploratory flags remain archived. No-match cases form a separate acceptance\ngate, including all-empty batches, nonanchor misses, first/later ranges, missing\nendpoints, empty intersections, exclusions, tiny/wide/adaptive and Local paths.\n\n'
c=json.loads((r/'counter/comparison.json').read_text())
for mode in ['single','two','two-contiguous','three-contiguous','unique','nil','tail','eq-miss','range-miss','late','all-nil']:
 a,b=c['baseline'][mode],c['candidate'][mode];s+=f"Untimed {mode}: visits {a['visited']} -> {b['visited']}, pointer comparisons {a['pointer']} -> {b['pointer']}, flag writes {a['flags']} -> {b['flags']}, peak fixed live scratch {a['peak']} -> {b['peak']} bytes; {a['getters']} getters unchanged.\n"
s+='Counters include classification, probing, scattering and legacy scans; they\nrun only in separate diagnostic clones. Getter trace and output hashes agree.\n\n'
for label,title in [('cold-build','Cold Build'),('repeated-build','Repeated Build'),('retained','Retained heap')]:
 d=data(label);name=next(iter(d))[0];unit='retained-B/index' if label=='retained' else 'ns/op';s+=title+': '+metric(label,name,unit)+'.\n'
s+='\nThe explicit resource gate checks '+str(len(resources['metrics']))+' Search/fallback/retained metrics, with longer reproduction of every initial positive Search allocation movement. No confirmed increase remains; retained heap +0.036% is unresolved (p=0.132), not proof of equal memory.\n'
s+='\nWarm Typed allocations remain zero. Original-dump tests/examples, vet, lint and\nmeaningful race checks pass. '+(r/'diff-coverage.txt').read_text().splitlines()[0]+'.\n'
p=Path('docs/production-path-experiments.md');assert '## Accepted candidate 3:' not in p.read_text();p.write_text(p.read_text()+s)
p=Path('docs/production-path-experiment-plan.md');s=p.read_text().replace('candidate 3 is under investigation.','candidate 3 is accepted; candidate 2 follows.').replace('- [ ] Candidate 3: repeated batch grouping scans.',f'- [x] Candidate 3: repeated batch grouping scans; accepted `{phase}`.');p.write_text(s)
p=Path('redundant_grouping_benchmark_test.go');old=p.read_text();new=old.replace('// M1 Max, Go 1.27.3, P1/GOGC100; six 10000-call paired samples planned.','// M1 Max, Go 1.27.3, P1/GOGC100; calibrated paired samples versus c0f3c9db:\n// 128 groups: '+metric('confirm-combined','BenchmarkRedundantGrouping/Groups128/Width128/interleaved')+'.\n// Production, misses and lifecycle: docs/production-path-experiments.md.');assert old!=new
assert [x for x in old.splitlines() if not x.lstrip().startswith('//')]==[x for x in new.splitlines() if not x.lstrip().startswith('//')];p.write_text(new)
(r/'delivered-fixtures.json').write_text(json.dumps({p.name:{'measured_sha256':hashlib.sha256(old.encode()).hexdigest(),'delivered_sha256':hashlib.sha256(new.encode()).hexdigest(),'change':'Result comments only; non-comment lines unchanged.'}},indent=2)+'\n')
summary={'candidate':'3','commit':'perf: arrange diverse batch postings without repeated suffix scans','performance':'128 groups '+metric('confirm-combined','BenchmarkRedundantGrouping/Groups128/Width128/interleaved')+'; production mixed '+metric('confirm-combined','BenchmarkProductionBatch/Fresh/mixed/100')+'; no confirmed no-match regression.','decision':'Accept bounded stable posting grouping after the recorded linked-row, metadata and uint8-mark corrections. Return empty chunks before grouping; reuse first-group rows and fuse mark assignment with collection; preserve the bool-marked fused loop for remaining low-diversity groups; hash at width64+ only after an exact four-distinct prefix or sixteen-distinct spread proof. Keep posting identity, group and row order, getter budgets, collision resolution and per-group Local fallback. Temporary row-end tags are removed before filtering; no Index or pool growth. All required checks pass.'}
summary['decision']+=' A two-collision prefix limit and four-collision spread limit keep dense samples on the ordinary loop; captured-reference return removes a caller save but does not reduce the overall ABI frame. Supplemental hit/miss collision controls and late-collision correctness are checked separately from the identical production bank.'
(r/'summary.json').write_text(json.dumps(summary,indent=2)+'\n')

p=Path('redundant_grouping_collision_benchmark_test.go');old=p.read_text();x=collision_data['BenchmarkRedundantGroupingCollision/Width128/colliding/empty','ns/op']
new=old.replace('// Paired measurements are recorded in docs/production-path-experiments.md.',f"// M1 Max, Go 1.27.3, P1/GOGC100; six 100000-call pairs versus c0f3c9db:\n// Colliding empty/128: {x['baseline']:g} -> {x['candidate']:g} ns/op ({x['delta_percent']:+.2f}%, unresolved).\n// All eight hit/miss controls: docs/production-path-experiments.md.")
assert old!=new
assert [line for line in old.splitlines() if not line.lstrip().startswith('//')]==[line for line in new.splitlines() if not line.lstrip().startswith('//')]
p.write_text(new)
manifest=json.loads((r/'delivered-fixtures.json').read_text());manifest[p.name]={'measured_sha256':hashlib.sha256(old.encode()).hexdigest(),'delivered_sha256':hashlib.sha256(new.encode()).hexdigest(),'change':'Result comments only; non-comment lines unchanged. This fixture is in the supplemental collision harness.'};(r/'delivered-fixtures.json').write_text(json.dumps(manifest,indent=2)+'\n')
