import json,statistics,importlib.util,pathlib,subprocess,shutil,hashlib
R=pathlib.Path('/private/tmp/ruleix-release-fixed-20261208');REPO=pathlib.Path('/Users/albertsultanov/Project/ruleix');pair=R/'pair';request=json.loads((R/'request.json').read_text())
spec=importlib.util.spec_from_file_location('rank',REPO/'docs/experiments/cardinality-work/significance.py');rank=importlib.util.module_from_spec(spec);spec.loader.exec_module(rank)
def collect(pattern):
 rows=[];stats=[]
 for d in sorted(pair.glob(pattern)):
  rows+=json.loads((d/'run-summary.json').read_text());stats+=json.loads((d/'run-latency-significance.json').read_text())
  assert (d/'baseline-digest.json').read_bytes()==(d/'candidate-digest.json').read_bytes()
  if (d/'baseline-digest.json.boundary.json').exists():assert (d/'baseline-digest.json.boundary.json').read_bytes()==(d/'candidate-digest.json.boundary.json').read_bytes()
  assert len(list(d.glob('run-*-*.txt')))==12
  for p in d.glob('run-*-*.txt'):assert '\nPASS\n' in p.read_text(),p
 return rows,stats
rows,stats=collect('search-*');confirm,confirm_stats=collect('confirm-*');lookup={(x['benchmark'],x['unit']):x for x in rows};assert sum(x['unit']=='ns/op' for x in rows)==106
selection=json.loads((R/'confirmation-selection.json').read_text());assert {x['benchmark'] for x in confirm if x['unit']=='ns/op'}==set(selection['cases'])
latency=json.loads((R/'latency/results.json').read_text());memory=json.loads((R/'memory/results.json').read_text());assert len(latency)==len(memory)==36
lat=[];mem=[];zeros=0
for scenario in ['cold','warm-rebuild','clean-rebuild']:
 l={'scenario':scenario};m={'scenario':scenario}
 for v in ['baseline','candidate']:
  a=[x for x in latency if x['scenario']==scenario and x['variant']==v];b=[x for x in memory if x['scenario']==scenario and x['variant']==v];assert len(a)==len(b)==6
  times=[x['measured']['latency_ns'] for x in a];l[v]={'median_ns':statistics.median(times),'samples_ns':times,'range_ns':[min(times),max(times)],'gc_counts':[x['measured']['gc_cycles_during_stage'] for x in a]}
  keys=['input_heap_bytes','stage_start_heap_bytes','observed_peak_heap_bytes','peak_above_input_bytes','end_before_gc_heap_bytes','post_gc_heap_bytes','retained_above_input_bytes','stage_allocated_bytes','stage_allocations','heap_max_sampling_gap_ns','gc_cycles_during_stage'];m[v]={k:statistics.median(x['measured'][k] for x in b) for k in keys}
  rss=[]
  for x in b:
   assert x['measured']['rows']==96630;zeros+=sum(s['rss_bytes']==0 for s in x['rss_samples']);good=[s['rss_bytes'] for s in x['rss_samples'] if s['stage']=='retained' and s['rss_bytes']>0];assert good;rss.append(good[-1])
  peaks=[x['rss_peak_during_stage_bytes'] for x in b];m[v]['rss_peak_bytes']=statistics.median(peaks);m[v]['rss_post_gc_bytes']=statistics.median(rss);m[v]['rss_peak_range_bytes']=[min(peaks),max(peaks)];m[v]['rss_post_gc_range_bytes']=[min(rss),max(rss)]
 l['delta_percent']=100*(l['candidate']['median_ns']/l['baseline']['median_ns']-1);l['rank_p']=rank.rank_pvalue(l['baseline']['samples_ns'],l['candidate']['samples_ns']);lat.append(l);mem.append(m)
summary={'request':request,'search':rows,'search_statistics':stats,'independent_confirmation':confirm,'confirmation_statistics':confirm_stats,'build_latency':lat,'memory':mem,'rss_zero_observations':zeros,'rss_policy':'Preserve raw zeros; use last positive retained-stage RSS for derived post-GC values. No timing or Go-heap samples excluded.'};(R/'comparison.json').write_text(json.dumps(summary)+'\n')
modules={v:{n:hashlib.sha256((pair/(v+'-src')/n).read_bytes()).hexdigest() for n in ['go.mod','go.sum']} for v in ['baseline','candidate']};assert modules['baseline']==modules['candidate'];(R/'module-identities.json').write_text(json.dumps(modules)+'\n')
p=REPO/'docs/release-fixed-20261208-comparison.md';text=p.read_text();assert '## Search results' not in text
text+='''
## Search results

Times are microseconds per public Search call, not per condition. Mean is the
median process ns/op from the common harness; it includes destination resets
and per-call timing bookkeeping. Per-request p99/p99.9 use the same clocks on
both versions. Input generation, Build and output allocation are outside timing.
Tiny/medium/broad names describe anchor posting counts, not guaranteed final
matches. Repeated identical is a pure-hit control (zero empty offers in scalar
verification); its width-one prefix equals Repeated mixed/1. Fresh mixed is a
mixture: in the 128-request verification prefix, 1,044/12,800 conditions match.
This census is not a measurement of live traffic or the full timing run.

| Case | Release mean us | Corrected mean us | Mean delta | p99 release/current us | p99.9 release/current us | B/allocs release -> current |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
'''
for name in sorted({x['benchmark'] for x in rows if x['unit']=='ns/op'}):
 m,p99,p999,byte,alloc=[lookup[name,u] for u in ['ns/op','p99-ns/request','p99.9-ns/request','B/op','allocs/op']]
 short=name.replace('BenchmarkProductionBatch/','').replace('BenchmarkAuditProductionBoundary/','Boundary/').replace('BenchmarkRedundantProductionMiss/','Range/')
 text+=f"| {short} | {m['baseline']/1000:.3f} | {m['candidate']/1000:.3f} | {m['delta_percent']:+.2f}% | {p99['baseline']/1000:.3f}/{p99['candidate']/1000:.3f} | {p999['baseline']/1000:.3f}/{p999['candidate']/1000:.3f} | {byte['baseline']:g}/{alloc['baseline']:g} -> {byte['candidate']:g}/{alloc['candidate']:g} |\n"
text+='''
## Independent checks of apparent slowdowns

All initial means above +1%, p99.9 above +10% and exploratory slower latency
flags receive a separate interleaved comparison. Fresh cases use 50,000 calls;
Repeated/range cases use 100,000. Initial samples remain above and are never
pooled with confirmation. Rank tests are exploratory, without multiplicity
adjustment; non-significance does not establish equivalence.

| Case | Unit | Initial delta | Independent baseline/current | Independent delta | Rank p |
| --- | --- | ---: | ---: | ---: | ---: |
'''
for x in confirm:
 if x['unit'] not in ['ns/op','p99-ns/request','p99.9-ns/request']:continue
 a=lookup[x['benchmark'],x['unit']];s=next(y for y in confirm_stats if y['benchmark']==x['benchmark'] and y['unit']==x['unit'])
 text+=f"| {x['benchmark'].replace('BenchmarkProductionBatch/','').replace('BenchmarkAuditProductionBoundary/','Boundary/').replace('BenchmarkRedundantProductionMiss/','Range/')} | {x['unit']} | {a['delta_percent']:+.2f}% | {x['baseline']:g}/{x['candidate']:g} | {x['delta_percent']:+.2f}% | {s['p_two_sided']:.4f} |\n"
if not confirm:text+='| No cases meet the declared follow-up criteria | | | | | |\n'
text+='''
## Build and rebuild speed

One uninstrumented target Build per fresh process; input decoding and schema/
builder construction are excluded. Rebuild uses the same reusable builder and
same rows/IDs, with the old index kept alive through construction. These are
full Build operations, not incremental updates. No heap/RSS observer runs in
these timing processes. Median and min-max cover six samples per version.

| Scenario | Release ms | Current ms | Delta | Release/current min-max ms | Rank p |
| --- | ---: | ---: | ---: | ---: | ---: |
'''
for x in lat:
 a,b=x['baseline'],x['candidate'];ar=a['range_ns'];br=b['range_ns'];text+=f"| {x['scenario']} | {a['median_ns']/1e6:.3f} | {b['median_ns']/1e6:.3f} | {x['delta_percent']:+.2f}% | {ar[0]/1e6:.2f}–{ar[1]/1e6:.2f} / {br[0]/1e6:.2f}–{br[1]/1e6:.2f} | {x['rank_p']:.4f} |\n"
text+='''
Build deltas change direction between scenarios; none is statistically resolved
in these six-sample comparisons. This is not a proof of identical performance.
All timed Build stages report zero GC cycles.

## Build and rebuild memory

MB means 1,000,000 bytes. Input baseline is about 18.05 MB and includes loaded
rows/IDs, schema, builder and observer. Incremental heap is above that baseline;
it is not whole-process memory. Retained increments include one current index
and the reusable builder. The old index reference is released after construction,
then two GCs run. Shared input and builder-held state remain alive.

Warm-rebuild includes uncollected first-build temporaries; clean-rebuild runs
two GCs before the target build. Both keep the old index alive until the new
one finishes. No GC occurs during these observed build stages; the end-of-build
heap sample is included in each peak. Nominal heap sampling is 1 ms; actual
maximum scheduling gaps are recorded. Peaks are observed samples, not a general
guarantee against unsampled short spikes on other workloads.

| Scenario | Peak additional heap release/current MB | Retained additional heap release/current MB | Stage allocated release/current MB |
| --- | ---: | ---: | ---: |
'''
for x in mem:
 a,b=x['baseline'],x['candidate'];text+=f"| {x['scenario']} | {a['peak_above_input_bytes']/1e6:.4f}/{b['peak_above_input_bytes']/1e6:.4f} | {a['retained_above_input_bytes']/1e6:.4f}/{b['retained_above_input_bytes']/1e6:.4f} | {a['stage_allocated_bytes']/1e6:.4f}/{b['stage_allocated_bytes']/1e6:.4f} |\n"
text+='\n| Scenario | Absolute peak Go heap release/current MB | Heap at return before GC release/current MB | Absolute post-GC heap release/current MB |\n| --- | ---: | ---: | ---: |\n'
for x in mem:
 a,b=x['baseline'],x['candidate'];text+=f"| {x['scenario']} | {a['observed_peak_heap_bytes']/1e6:.4f}/{b['observed_peak_heap_bytes']/1e6:.4f} | {a['end_before_gc_heap_bytes']/1e6:.4f}/{b['end_before_gc_heap_bytes']/1e6:.4f} | {a['post_gc_heap_bytes']/1e6:.4f}/{b['post_gc_heap_bytes']/1e6:.4f} |\n"
text+='''
RSS covers the entire process, including input, code and resident runtime pages.
It is sampled externally at nominal 5 ms, with a 40 ms post-GC window. Go GC
does not make RSS equal to live Go heap. Process medians vary in both directions
and ranges overlap; do not infer a precise index-memory change from RSS alone.

| Scenario | Peak RSS release/current MB | RSS after GC release/current MB | Peak RSS ranges release/current MB |
| --- | ---: | ---: | ---: |
'''
for x in mem:
 a,b=x['baseline'],x['candidate'];ar=a['rss_peak_range_bytes'];br=b['rss_peak_range_bytes'];text+=f"| {x['scenario']} | {a['rss_peak_bytes']/1e6:.2f}/{b['rss_peak_bytes']/1e6:.2f} | {a['rss_post_gc_bytes']/1e6:.2f}/{b['rss_post_gc_bytes']/1e6:.2f} | {ar[0]/1e6:.2f}–{ar[1]/1e6:.2f} / {br[0]/1e6:.2f}–{br[1]/1e6:.2f} |\n"
text+=f'\nRaw RSS exit observations of zero ({zeros}) are preserved; derived post-GC RSS uses the last positive retained-stage observation. No latency or Go-heap sample is excluded.\n\n## Evidence\n\n[Reproduction scripts, source identities and every sample](experiments/release-fixed-20261208/README.md). Production source, the private dump and unrelated user changes are not committed by this reporting task.\n'
assert len(text.splitlines())<=500;p=REPO/'docs/release-fixed-20261208-comparison.md';p.write_text(text)
D=REPO/'docs/experiments/release-fixed-20261208';D.mkdir()
for p in R.glob('*.py'):shutil.copyfile(p,D/p.name)
for p in R.glob('*.go'):shutil.copyfile(p,D/(p.name+'.txt'))
subprocess.run(['python3',str(REPO/'docs/experiments/dispatch-candidates/archive.py'),str(R),str(D/'evidence')],check=True)
(D/'README.md').write_text('''# Stable release/current corrected-source comparison

[Maintained results](../../release-fixed-20261208-comparison.md) contain all
Search means/tails, independent follow-ups, Build/rebuild timing and memory.

## Reproduction

Use a new private task directory and provide the original private production
dump. R/REPO constants preserve exact original paths and must be adjusted on a
different machine. The shared release/public runners must be present. Source
revisions are frozen in request.json; staged/local files are not input.

workflow.py runs driver.py prepare, latency, memory and search serially. Each
heavy stage holds the shared exclusive nonblocking benchmark lock. Search uses
106 cases, six interleaved processes/variant, 150 ms calibration and a 100,000
call cap. The same fixtures are installed on both extracted production sources.

Test-only .go.txt probes must be copied to the private task directory as .go
before preparation. latency_probe_test.go times one target Build per process
without observers. lifecycle_probe_test.go separately samples heap; the parent
samples process RSS. Each mode has six independent processes per binary.
Input/schema loading is outside Build timing. Rebuild reuses the builder with
the old index alive; after construction it drops the old reference and runs GC
before retained-heap observation. Cold/warm/clean modes must not be pooled.

After the full matrix, confirm.py independently repeats every initial mean delta
above1%, p99.9 above10% or exploratory slower latency flag. Fresh follow-ups use
50,000 calls, other cases100,000. This repeats compact banks or generates only
the declared Fresh requests; there is no prebuilt million-request bank. Original
and confirmation samples remain separate. report.py verifies digests/PASS counts
and produces tables, exact rank statistics and memory summaries.

Memory after GC is incremental index-plus-builder heap above the input baseline,
not pure index size. RSS is whole-process sampled memory. Raw zero RSS exit-race
observations remain; derived post-GC RSS uses the last positive observation.
All source/fixture/module/binary identities, actual scheduling gaps, commands,
load samples and raw outputs are preserved under evidence/. Long text is split,
long JSON compacted and source/archive hashes recorded in archive.json.
Private input, executables and extracted source trees are excluded.
''')
print('Verified and archived106 Search cases,36 latency and36 memory processes; report lines',len(text.splitlines()))
