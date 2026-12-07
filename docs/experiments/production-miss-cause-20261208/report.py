import json,pathlib,subprocess,shutil,hashlib
R=pathlib.Path('/private/tmp/ruleix-miss-cause-20261208');REPO=pathlib.Path('/Users/albertsultanov/Project/ruleix')
def collect(root,pattern):
 rows=[];stats=[]
 for d in sorted(root.glob(pattern)):
  if not d.is_dir():continue
  rows+=json.loads((d/'run-summary.json').read_text());stats+=json.loads((d/'run-latency-significance.json').read_text())
  assert (d/'baseline-digest.json').read_bytes()==(d/'candidate-digest.json').read_bytes()
  if (d/'baseline-digest.json.boundary.json').exists():assert (d/'baseline-digest.json.boundary.json').read_bytes()==(d/'candidate-digest.json.boundary.json').read_bytes()
  assert len(list(d.glob('run-*-*.txt')))==12
  for p in d.glob('run-*-*.txt'):assert '\nPASS\n' in p.read_text(),p
 return {'rows':rows,'statistics':stats}
main=collect(R/'nil-cache','full-*');working=collect(R/'nil-working','full-*');assert sum(x['unit']=='ns/op' for x in main['rows'])==52;assert sum(x['unit']=='ns/op' for x in working['rows'])==106
runs={}
runs['original']=collect(R/'clock-pair','clock-controls')
for v in ['move-shared','move-reset','nil-cache']:runs[v]=collect(R/v,'miss-controls')
runs['parent-misses']=collect(R/'parent-fixed','miss-confirmation');runs['parent-production']=collect(R/'parent-fixed','production-confirmation')
checks=json.loads((R/'checks/results.json').read_text());assert len(checks)==6 and all(x['exit_code']==0 for x in checks)
for v,d in [('main',main),('working',working)]:
 assert not [x for x in d['statistics'] if x['state']=='slower'],(v,'Slower flag requires focused investigation before admission')
 for x in d['rows']:
  if x['unit'] in ['B/op','allocs/op']:assert x['candidate']<=x['baseline'],x
for variant in ['move-shared','move-reset','nil-cache','nil-working']:
 d=R/variant;meta=json.loads((d/'prepared.json').read_text());changed={}
 for p in (d/'candidate-src').glob('*.go'):
  if p.name.endswith('_test.go'):continue
  b=d/'baseline-src'/p.name
  if not b.exists() or b.read_bytes()!=p.read_bytes():changed[p.name]=p.read_text()
 (d/'candidate-source-patch.json').write_text(json.dumps({'origin':meta['candidate']['revision'],'files':changed})+'\n')
tails={v:collect(R/v,'tail-*independent') for v in ['nil-cache','nil-working']}
for v,d in tails.items():assert not [x for x in d['statistics'] if x['state']=='slower'],(v,'Independent tail repeat requires investigation')
mean_repeat=collect(R/'nil-cache','mean-independent')
assert not [x for x in mean_repeat['statistics'] if x['state']=='slower'],'Independent mean repeat requires investigation'
summary={'mean_repeat':mean_repeat,'tail_repeats':tails,'main_52':main,'working_106':working,'focused_comparisons':runs,'checks':checks,'limitations':'Exploratory rank tests without multiplicity adjustment; six processes/side, finite production-data cohorts, not live traffic. Exact hardware cache/predictor event not measured.'};(R/'summary.json').write_text(json.dumps(summary)+'\n')
text=(REPO/'docs/production-miss-cause.md').read_text();assert '## Findings' not in text
text+='''
## Findings

The regression is sensitive to the placement of the existing request-cleanup
code, rather than additional range filtering on the rejecting query. This is
supported by two declared source-relocation controls, not just address inspection.
The added batchSharedBoundMask occupies 368 bytes of non-generic machine code.
Its insertion shifts bitmapPool.resetLocal and localNodeCache.reset by exactly
368 bytes. The parent starts are 0x10019eb50 / 0x1001a1e40; f6e355f4 starts are
0x10019ecc0 / 0x1001a1fb0 in the common diagnostic images.

Moving only the shared helper to a later file restores both cleanup addresses
and improves original zero/1 from 312.5 to 304.3 ns (-2.62%). A second control
moves only localNodeCache.reset, preserving its body and retaining the adaptive
algorithm: original zero/1 improves 310.0 -> 305.1 ns (-1.58%), uninterrupted
zero/1 244.1 -> 236.65 ns (-3.05%). The relocation trials are diagnostic and
are not shipped as an address-dependent fix. They demonstrate placement
sensitivity at this code region. They do not identify a particular instruction
cache miss or branch-predictor event, nor prove that no other shifted symbol
contributes. Xcode CPU-counter recording is unavailable with the installed
Command Line Tools. Hardware-event attribution remains unmeasured.

### Why the earlier profiles were insufficient

The original short benchmark stops/restarts its timer every 256 requests.
Profiles of that harness were dominated by runtime/memory-stat operations.
The uninterrupted control performs the same direct public Search over a fixed
256-condition ring, without clocks in each iteration or repeated timer stops.
It retains the original absent-key distribution and checks the empty results.
In the fresh parent/main control, uninterrupted means are 241.7 -> 245.8 ns
for zero (+1.70%) and 324.6 -> 331.1 ns for storezero (+2.00%). Thus clocks
are not a complete explanation of the observed regression.

The uninterrupted five-million-call profiles expose a substantial existing
cleanup cost. Every context close visits every node cache; each reset builds
an 80-byte array of five interface values and iterates/type-tests it even when
all five are nil. Those caches are never initialized on early equality misses
and many Typed-only requests. Assembly preserves this copy/test work in the
original versions. The adaptive commit changes where it executes, while the
logical work predates that commit.

### Accepted correction

localNodeCache.reset now returns immediately when all five cache fields are
nil. It avoids the temporary interface array and its five-element reset loop
for an uninitialized node. A populated or typed-nil field follows the original
reset implementation; existing cache objects, borrowed references, observers,
context epochs and pooling rules retain their lifecycle. No field, retained
array, cache flag, getter call or cardinality computation is added. The matched
fix keeps both cleanup function start addresses at their f6e355f4 positions.
Disassembly shows the all-nil return before the temporary array zero/copy
operations; the correction does not restore the parent addresses.

The first matched f6e355f4/fix samples show original zero/1 311.7 -> 196.3 ns
(-37.02%) and storezero/1 399.2 -> 294.8 ns (-26.15%). Uninterrupted zero is
243.6 -> 131.9 ns (-45.85%). Paired CPU/allocation profiles are retained;
localNodeCache.reset flat samples fall substantially after the empty path
avoids the copy/test loop. These percentages do not assign individual cycles.
The correction removes redundant work instead of depending on file order.

## Final acceptance measurements

All cases use the original private production dump, SHA256
ad126179e389201fdacc5b2ab5ff202e76506340ee2d9b3f5207a96d14ec9472,
96,630 rows and 1,447 IDs. Apple M1 Max, Go 1.27.3 darwin/arm64, P1/GOGC100.
The public harness is pinned at f6e355f4. Each comparison has six interleaved
process samples per side (A/B/B/A/A/B twice), shared source fixtures and scalar/
result digests. Source and binary hashes identify every patched image; an origin
revision is not a claim that a private prototype is unmodified.

The full main screen covers 52 cases; the actual current accepted checkpoint
4defde49 receives 106 cases including patterns and widths 16/32/64. Each uses
150 ms calibration with a 100,000-call cap and identical counts on both sides.
The focused sub-microsecond miss controls use 500,000 calls/sample. A fresh
independent parent/fix comparison uses 20,000 calls for the three production
Fresh/100 cohorts. These reuse compact banks or generate only the declared
fresh requests, never a prebuilt million-request bank. Profiles alone use
five million repeated calls and are excluded from acceptance samples.

Full matrix mean/p99/p99.9 screens have no statistically resolved slower case,
and no B/op or allocs/op increase. Tests are exploratory without multiplicity
adjustment: this is measured coverage, not an equivalence proof for arbitrary
production traffic. Build code and retained representations are unchanged;
Build memory is not remeasured. Root production source exactly matches the
verified patched 4defde49 snapshot before source checks.

| Comparison | Case | Baseline ns | Fixed ns | Mean delta |
| --- | --- | ---: | ---: | ---: |
'''
for label,data,names in [('main/fix, full screen',main,['BenchmarkProductionBatch/Repeated/zero/1','BenchmarkProductionBatch/Repeated/storezero/1','BenchmarkProductionBatch/Fresh/mixed/100','BenchmarkProductionBatch/Fresh/broad/100']),('current checkpoint/fix',working,['BenchmarkProductionBatch/Repeated/zero/1','BenchmarkProductionBatch/Repeated/storezero/1','BenchmarkProductionBatch/Fresh/mixed/100','BenchmarkProductionBatch/Fresh/broad/100']),('parent/fix independent',runs['parent-misses'],None),('parent/fix independent',runs['parent-production'],None)]:
 for x in data['rows']:
  if x['unit']!='ns/op' or names is not None and x['benchmark'] not in names:continue
  text+=f"| {label} | {x['benchmark'].replace('BenchmarkProductionBatch/','')} | {x['baseline']:g} | {x['candidate']:g} | {x['delta_percent']:+.2f}% |\n"
text+='\n### Independent checks of positive initial means\n\nBoth main/fix initial mean deltas above 1% receive a separate 50,000-call, six-sample interleaved comparison. No initial sample is pooled into confirmation.\n\n| Case | Baseline ns | Fixed ns | Repeat mean delta | Rank p |\n| --- | ---: | ---: | ---: | ---: |\n'
for x in mean_repeat['rows']:
 if x['unit']!='ns/op':continue
 stat=next(s for s in mean_repeat['statistics'] if s['benchmark']==x['benchmark'] and s['unit']==x['unit'])
 text+=f"| {x['benchmark'].replace('BenchmarkProductionBatch/','')} | {x['baseline']:g} | {x['candidate']:g} | {x['delta_percent']:+.2f}% | {stat['p_two_sided']:.4f} |\n"
text+='\n### Independent repeats of selected tail outliers\n\nAll initial p99.9 increases above 10% were independently repeated. The two largest per matrix use 100,000 calls/case; the remaining cases use 50,000. Each repeat has six new interleaved samples per binary. Original samples are preserved; they are not pooled with confirmation. Positive differences with unresolved rank tests are not equivalence proofs.\n\n| Source | Case | Initial p99.9 delta | Repeat baseline/fix ns | Repeat delta | Rank p |\n| --- | --- | ---: | ---: | ---: | ---: |\n'
for selection in json.loads((R/'tail-confirm-selection.json').read_text())+json.loads((R/'tail-remaining-selection.json').read_text()):
 data=tails[selection['variant']]
 for initial in selection['initial']:
  x=next(x for x in data['rows'] if x['benchmark']==initial['benchmark'] and x['unit']==initial['unit']);stat=next(x for x in data['statistics'] if x['benchmark']==initial['benchmark'] and x['unit']==initial['unit'])
  text+=f"| {selection['variant']} | {x['benchmark'].replace('BenchmarkProductionBatch/','')} | {initial['delta_percent']:+.2f}% | {x['baseline']:g}/{x['candidate']:g} | {x['delta_percent']:+.2f}% | {stat['p_two_sided']:.4f} |\n"
text+='''
## Source checks and delivery

The added tests cover all five populated slot positions and the all-nil path,
including one reset call and preservation of reusable cache objects. Full tests
with the original dump and examples, vet, lint, focused concurrent-context race
checks and changed executable-line coverage pass. Exact coverage and commands
are archived; no source files besides the guard and its tests are changed.

[Scripts, raw measurements, profiles, assembly and source patches](experiments/production-miss-cause-20261208/README.md).
'''
assert len(text.splitlines())<=500;(REPO/'docs/production-miss-cause.md').write_text(text)
D=REPO/'docs/experiments/production-miss-cause-20261208';D.mkdir()
for p in R.glob('*.py'):shutil.copyfile(p,D/p.name)
shutil.copyfile(R/'clock_probe_test.go',D/'clock_probe_test.go.txt')
subprocess.run(['python3',str(REPO/'docs/experiments/dispatch-candidates/archive.py'),str(R),str(D/'evidence')],check=True)
(D/'README.md').write_text('''# f6e355f4 miss cause and correction evidence

[Maintained findings](../../production-miss-cause.md) explain the scope,
causal limits, accepted guard and all acceptance checks. No private dump,
executable binaries or source snapshots are archived.

## Reproduction

Use a new private task directory and provide the original production dump.
Scripts retain exact original R/REPO/OLD constants for provenance; change them
for a different environment, including the boundary fixture's source path.
The shared release/public runners serialize heavy work with the nonblocking
exclusive /private/tmp/ruleix-benchmark.lock. Do not overlap any steps.

Run run.py prepare, measure and profile for the common parent/main clock-control
images. clock_probe_test.go.txt is installed as a test-only source in both frozen
snapshots. It complements the original benchmark, preserving its results/tails.

trial.py takes VARIANT and PHASE. Variants move-shared and move-reset perform
only the declared source relocations. nil-cache adds the all-nil guard to main.
Use prepare, measure and profile phases with fresh output directories. full.py
nil-cache runs the full 52-case matrix on its frozen images. For nil-working,
set RULEIX_CAUSE_ORIGIN to full 4defde49492a3b7c883250edbe5a1fe09561b6a2:
trial.py nil-working prepare followed by full.py nil-working runs 106 cases.
The boundary fixture is the earlier audit's archived identical test source.

parent-confirm.py links existing matching-harness binaries into a new declared
pair and collects fresh independent samples. It never pools earlier timings.
checks.py validates actual source hashes then runs the full tests/coverage,
vet/lint, targeted race tests and diff checks under the same exclusive lock.
reset-assembly.py and final-assembly.py capture the relevant disassembly;
symbols.py reads Mach-O addresses without executing or modifying binaries.

Every prepared.json records actual production/fixture/executable identities;
origin revisions do not imply unpatched candidates. candidate-source-patch.json
contains complete changed file contents relative to its frozen origin, including
added relocation files. All full matrices and rank tests, including nonselected
cases, are in evidence/. Profiles are diagnostic, not acceptance timings. The
finite banks represent stress distributions over the real dump, not measured
live request frequencies. Archive manifests describe normalization and record
source/archive hashes. Long text is split, long JSON compacted and coverage
compressed without dropping samples.
''')
print('Verified and archived 52+106 cases, independent comparisons and six source checks')
