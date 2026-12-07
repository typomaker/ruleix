import json,pathlib,subprocess,shutil
R=pathlib.Path('/private/tmp/ruleix-miss-localization-20261207');REPO=pathlib.Path('/Users/albertsultanov/Project/ruleix');OLD=pathlib.Path('/private/tmp/ruleix-release-main-20261207/pair')
selected=[('release -> 70d89aa1',R/'midpoint70/miss'),('release -> 198aecdf',R/'midpoint198/miss'),('release -> d9aabc82',R/'midpointd9/miss'),('release -> f6e355f4 repeat',OLD/'localization-target-repeat'),('fb79e4e9 -> f6e355f4',R/'last-parent/miss'),('same parent pair, independent repeat',R/'last-parent/independent-confirmation'),('f6e355f4 -> split prototype, misses',R/'split-ranked/miss'),('f6e355f4 -> split prototype, hits',R/'split-ranked/hits')]
records=[]
for label,d in selected:
 a=(d/'baseline-digest.json').read_bytes();assert a==(d/'candidate-digest.json').read_bytes()
 raw=list(d.glob('run-*-*.txt'));assert len(raw)==12
 for p in raw:assert '\nPASS\n' in p.read_text(),p
 rows=json.loads((d/'run-summary.json').read_text());stats=json.loads((d/'run-latency-significance.json').read_text());metadata=json.loads((d/'metadata.json').read_text());records.append({'label':label,'rows':rows,'statistics':stats,'metadata':metadata})
(R/'localization-summary.json').write_text(json.dumps(records)+'\n')
p=REPO/'docs/production-miss-localization.md';text=p.read_text();text+='''
## Measured outcome

Only the reproducible part of the regression is localized. Comparing the final
commit f6e355f4427d22470cfe5f19795c2fda8767be2b with its immediate parent
fb79e4e9 reproduces zero/1 slowing from 304.0 to 312.1 ns (+2.66%, rank
p=0.00216); a separate six-sample repeat gives 307.1 to 312.65 ns (+1.81%,
p=0.01515). Do not pool these series to manufacture independent confirmation.
Storezero/1 moves +1.41% and +1.94%, with p=0.06061/0.06494: the direction
agrees but its boundary is not established to the same confidence.

The original release/main binary pair also receives a fresh independent repeat:
zero/1 +2.26%, storezero/1 +1.97%, zero/5 +1.11%, zero/15 +1.38% and slotzero/5
-1.16%. Thus the earlier five-case slowdown must not be presented as one stable
uniform effect. Short-batch attribution remains unresolved. Checkpoint results
are directional screens, not equivalence proofs or a monotonic bisect oracle.

All measurements use Apple M1 Max, Go 1.27.3 darwin/arm64, GOMAXPROCS=1,
GOGC=100 and the identical public f6e355f4 test harness. Extra lifecycle/range
fixtures match the original comparison byte-for-byte, including on intermediate
revisions. Dump SHA256:
`ad126179e389201fdacc5b2ab5ff202e76506340ee2d9b3f5207a96d14ec9472`.
Miss samples use 500,000 calls; the six focused hit controls use 5,000 calls.
A/B/B/A/A/B twice gives six samples per version. Tests are exploratory with no
multiple-comparison adjustment; the selected zero/1 follow-up is separate.
Source compilation and measurements hold the shared nonblocking exclusive lock.

### Cause: established facts and remaining hypothesis

The implicated final commit changes five adaptive Between implementation files.
For zero/1, Search takes the ordinary single-condition path, ranks an absent
CustomerUUID equality and returns before materialization or Between masks.
The added adaptive row processing does not execute in this request. The
storezero/1 path similarly rejects during equality ranking. No new loop over
candidate IDs or additional cardinality operation is established on these paths.

Matched disassembly shows the same 1,172 instructions and 1,136-byte frame for
the production-shape searchAllMatches function on the parent and final commit.
The inspected Search dispatch, Local loop, ranking and equality functions also
retain their instruction counts. Several instruction texts differ only in
address construction for static objects; CALL relocation encodings and code/data
addresses also change. The raw assembly and a per-symbol textual comparison are
preserved. This establishes changed image placement and references, not an
extra executed filter or proof of a cache/predictor cause. Some compared code
starts retain identical offsets modulo 64, so simple cache-line alignment is
not a sufficient explanation.

Five-million-call diagnostic profiles are collected for both versions, with
CPU, allocation and search-label views. They reuse the finite request bank;
they do not generate five million distinct requests. The search-filtered
profiles contain only tens of milliseconds in benchmark code and are dominated
by runtime.kevent samples. They cannot resolve a 5–8 ns per-call cause. Profile
percentages are not used to attribute the regression, and profile timings are
not mixed into acceptance samples. CPU front-end/data-layout sensitivity is a
hypothesis. No exact instruction, cache miss or compiler defect is proven.

### Focused correction trial

A private prototype extracts post-ranking materialization/output into
finishRankedAllMatches. It retains the ranked operands without replaying getters
or cardinality estimates. The initial function frame falls from 1,136 to 656
bytes; the successful-result helper has an 848-byte frame. This tests whether
avoiding the larger frame on an empty ranking removes the slowdown.

It does not meet the correction criterion: zero/1 is 309.05 -> 312.90 ns
(+1.25%, exploratory), storezero/1 401.65 -> 404.25 ns (+0.65%). Short misses
range from -0.74% to +0.25%. Mixed Fresh/100 is -0.49%, but broad/1 +1.45%
and mixed/1 +1.16% provide no basis to claim a universally safe improvement.
Before setting this prototype aside, paired CPU/allocation profiles and assembly
were captured. It remains an unaccepted experiment, not evidence that splitting
is inherently slower. No production code is changed or rolled back by this task.

All measured scalar/result digests agree. No added timed B/op or allocs/op is
observed in the prototype controls. These are private probe checks, not a full
release validation of an accepted source patch. No retained Index/context fields
change; build memory is not remeasured and no build-memory claim is made for
the prototype. The previous release/main memory comparison remains separate.

### Benefit and acceptance status

The final adaptive commit was motivated by less repeated range work for sparse
surviving rows. Its prior longer incremental production mixed comparison was
-3.99%, p99 -7.65%; see [the original evidence](adaptive-between.md#final-acceptance-and-cumulative-comparison).
The complete release/main comparison shows mixed Fresh/100 mean -6.50% and
p99 -10.54%. Those benefits do not establish that the early-miss slowdown is an
inherent cost, and do not authorize accepting a Search regression.

The immediate-parent boundary for zero/1 is reproducible. Exact microarchitectural
attribution and a safe correction remain unresolved. Do not mark the source
regression fixed, remove the adaptive optimization blindly, or claim that all
five prior mean flags share one cause. Further work needs a focused hypothesis
and stronger execution-level evidence; this bounded investigation does not
resume the paused optimization campaign or an unbounded layout-variant search.

## Comparable measurements

Values are medians across six processes, ns per public Search. Positive deltas
mean slower candidate. Full p99/p99.9, allocations, raw samples, independent
verification and commands are in the linked archive.

| Pair | Case | Baseline ns | Candidate ns | Mean delta | Exploratory rank p |
| --- | --- | ---: | ---: | ---: | ---: |
'''
for rec in records:
 for x in rec['rows']:
  if x['unit']!='ns/op':continue
  stat=next(s for s in rec['statistics'] if s['benchmark']==x['benchmark'] and s['unit']==x['unit']);name=x['benchmark'].replace('BenchmarkProductionBatch/','')
  text+=f"| {rec['label']} | {name} | {x['baseline']:g} | {x['candidate']:g} | {x['delta_percent']:+.2f}% | {stat['p_two_sided']:.4f} |\n"
text+='\n[Reproduction scripts, identities and raw evidence](experiments/production-miss-localization-20261207/README.md).\n';assert len(text.splitlines())<=500;p.write_text(text)
D=REPO/'docs/experiments/production-miss-localization-20261207';D.mkdir()
for p in R.glob('*.py'):shutil.copyfile(p,D/p.name)
shutil.copyfile(R/'split-index_search.go',D/'split-index_search.go.txt')
subprocess.run(['python3',str(REPO/'docs/experiments/dispatch-candidates/archive.py'),str(R),str(D/'evidence')],check=True)
subprocess.run(['python3',str(REPO/'docs/experiments/dispatch-candidates/archive.py'),str(OLD/'localization-target-repeat'),str(D/'original-image-repeat')],check=True)
(D/'README.md').write_text('''# Production early-miss localization evidence

See [the maintained findings](../../production-miss-localization.md) for scope,
results, uncertainty and the private correction trial. No source fix is accepted.

## Inputs and run parameters

Original production snapshot: 96,630 rows / 1,447 IDs. The private dump and test
executables are excluded. Go 1.27.3, Apple M1 Max, P1/GOGC100. Common fixtures
are pinned to f6e355f4, with the original comparison's lifecycle/range probes.
Each private source tree is extracted from its recorded revision. All source,
fixture and executable hashes, tool versions, invocations and load samples are
in prepared.json / measurement metadata. No working source is measured.

Five-miss screens use 500,000x and six interleaved samples per binary. Two
single-condition controls receive a separate immediate-parent confirmation.
Prototype hit controls use 5,000x. All full sample sets remain, including outliers.
Diagnostic profiles use five million repetitions over the fixed bank, and are
excluded from acceptance timings. Sampling limitations are in the report.

## Reproduction

Run scripts from a fresh private task directory; R/REPO/OLD constants preserve
exact original paths and must be adjusted elsewhere. Supply the original dump
and original comparison probe fixtures separately. The shared runners are
[release comparison](../../release-v0101-compare/run.py) and
[public comparison](../../public-production/run.py). Heavy work must hold the
shared nonblocking exclusive /private/tmp/ruleix-benchmark.lock and run serially.

Example: `python3 -u -B probe.py 70d89aa1 midpoint70` prepares a frozen pair and
runs the miss screen. Repeat for 198aecdf and d9aabc82, using a fresh label.
For the immediate parent comparison set RULEIX_LOCALIZATION_BASE=fb79e4e9 and
RULEIX_MISS_SINGLE_ONLY=1, and pass the full f6e355f4 revision as candidate.
`confirm-parent.py` repeats the prepared parent pair into a separate directory.
`recheck-target.py` repeats the original frozen release/main image pair.

`split-ranked.py` constructs the private prototype from the frozen main file.
Set RULEIX_LOCALIZATION_BASE to full f6e355f4 and RULEIX_SPLIT_RANKED=1 when
running probe.py with that same candidate revision and label split-ranked.
The candidate is intentionally patched before compilation; the origin revision
is not an assertion of unmodified source. Its actual production hashes and the
archived full prototype identify the measured implementation. The baseline
remains unmodified. `split-index_search.go.txt` is evidence, not live Go source.

`diagnose.py` and `diagnose-split.py` capture paired CPU/allocation profiles and
objdump text for the parent and prototype pairs respectively. `assembly-review.py`
compares disassembled instruction texts, not machine relocation bytes or semantic
execution counts. Read raw assembly around address constructions before
interpreting differences. report.py verifies sample counts/PASS and result-digest
identity before producing tables. Archive manifests record whitespace/splitting
normalization and source/archive hashes. Production source trees, executables
and private data are not archived.
''')
p=REPO/'docs/release-main-20261207-comparison.md';p.write_text(p.read_text()+'\nThe [early-miss localization follow-up](production-miss-localization.md) independently reproduces zero/1 slowing across f6e355f4 versus its immediate parent. Exact placement-level attribution remains unresolved; a frame-splitting prototype does not remove it and is not adopted.\n')
print('Verified',len(records),'measurement partitions; report',len(text.splitlines()),'lines')
