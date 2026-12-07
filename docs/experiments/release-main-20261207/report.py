import json,os,statistics
from pathlib import Path
R=Path(os.environ.get('RULEIX_COMPARISON_DIR','/private/tmp/ruleix-release-main-20261207'));pair=R/'pair';request=json.loads((R/'request.json').read_text());rows={};states={};counts={}
plan=json.loads((pair/'iteration-plan.json').read_text())
for count,names in plan['search'].items():
 directory=pair/('search-'+count)
 for p in directory.glob('run-summary*.json'):
  for x in json.loads(p.read_text()):rows[x['benchmark'],x['unit']]=x
 for x in json.loads((directory/'run-latency-significance.json').read_text()):states[x['benchmark'],x['unit']]=x
 for name in names:counts[name]=int(count)
assert len(counts)==52 and sum(x['unit']=='ns/op' for x in rows.values())==52
confirm={};confirm_states={}
for p in (pair/'confirm-no-match').glob('run-summary*.json'):
 for x in json.loads(p.read_text()):confirm[x['benchmark'],x['unit']]=x
for x in json.loads((pair/'confirm-no-match/run-latency-significance.json').read_text()):confirm_states[x['benchmark'],x['unit']]=x
assert len({k[0] for k in confirm if k[1]=='ns/op'})==8
memory=json.loads((R/'memory/results.json').read_text());memory_summary=[];zero_rss=0
for scenario in ['cold','warm-rebuild','clean-rebuild']:
 record={'scenario':scenario}
 for variant in ['baseline','candidate']:
  selected=[x for x in memory if x['scenario']==scenario and x['variant']==variant];assert len(selected)==6
  rss_after=[];rss_ranges=[]
  for x in selected:
   zero_rss+=sum(s['rss_bytes']==0 for s in x['rss_samples'])
   good=[s['rss_bytes'] for s in x['rss_samples'] if s['stage']=='retained' and s['rss_bytes']>0];assert good
   rss_after.append(good[-1])
  keys=['input_heap_bytes','stage_start_heap_bytes','observed_peak_heap_bytes','peak_above_input_bytes','retained_above_input_bytes','stage_allocated_bytes','stage_allocations','heap_max_sampling_gap_ns','gc_cycles_during_stage']
  measured={k:statistics.median(x['measured'][k] for x in selected) for k in keys}
  measured['rss_peak_bytes']=statistics.median(x['rss_peak_during_stage_bytes'] for x in selected);measured['rss_after_gc_bytes']=statistics.median(rss_after)
  measured['rss_peak_range_bytes']=[min(x['rss_peak_during_stage_bytes'] for x in selected),max(x['rss_peak_during_stage_bytes'] for x in selected)]
  record[variant]=measured
 memory_summary.append(record)
slower=[]
for key,x in confirm_states.items():
 if x['state']=='slower' and states[key]['state']=='slower':slower.append(x)
json_data={'request':request,'search_initial':list(rows.values()),'search_initial_exploratory_statistics':list(states.values()),'search_independent_confirmation':list(confirm.values()),'independent_confirmation_statistics':list(confirm_states.values()),'slower_in_both_series':slower,'memory':memory_summary,'rss_zero_correction':{'zero_observations':zero_rss,'policy':'Zero RSS reported by ps as a process exits is not a live-process observation. Keep all raw samples; derive post-GC RSS from the last strictly positive retained-stage observation. No latency or heap sample is excluded.'}}
(R/'comparison.json').write_text(json.dumps(json_data)+'\n')
out=[]
def add(s=''):out.extend(s.strip('\n').splitlines() if s else [''])
add('''# Latest stable release versus local main: Search and build memory

This is a fixed reporting comparison, not another optimization experiment.
Production source, the current working branch and unrelated user changes are
not part of the measured inputs and are not modified by the comparison.

## Fixed sources and method
''')
add(f"- Release `v0.10.1`: `{request['baseline_commit']}`. Latest stable remote tag verified.\n- Local `main`: `{request['candidate_commit']}`. Remote `origin/main` still points to the release; this report explicitly compares local main.\n- Original private dump: 96,630 rows, 1,447 IDs. SHA256 `{request['dump_sha256']}`.\n- Apple M1 Max, Go 1.27.3, P1/GOGC100; same public harness on both binaries.\n- 52 Search cases; six interleaved samples per binary, A/B/B/A/A/B twice. Baseline/candidate use identical iteration counts.\n- Independent confirmation of eight exploratory short-miss cases uses 500,000 calls/case to time these sub-microsecond paths; this reuses the fixed request bank and does not generate a million-request bank.\n- Both binaries pass independent production scalar/digest checks, including range misses, prefixes, order, multiplicity and bool.\n- The 156 initial mean/p99/p99.9 tests are exploratory, with no multiple-comparison adjustment. Confirmation is evaluated separately, never pooled back to claim independent reproduction. No universal regression-free claim is made.")
add('''
## Search results

Times are microseconds per public Search call, not per condition. Values are
medians of process means/tails. Build, generation and output allocation are
outside Search timing. Fresh uses unique complete 100-condition requests;
finite short prefixes use Repeated. These are production-data stress cohorts,
not measured production traffic frequencies. All initial samples are retained.
''')
def table(names):
 add('| Case | Calls/sample | Release mean | Main mean | Delta | p99 release/main | p99.9 release/main | B/allocs release/main |')
 add('| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |')
 for name in names:
  m=rows[name,'ns/op'];p=rows[name,'p99-ns/request'];q=rows[name,'p99.9-ns/request'];b=rows[name,'B/op'];a=rows[name,'allocs/op']
  add(f"| {name.replace('BenchmarkProductionBatch/','').replace('BenchmarkRedundantProductionMiss/','Range/')} | {counts[name]:,} | {m['baseline']/1000:.3f} | {m['candidate']/1000:.3f} | {m['delta_percent']:+.2f}% | {p['baseline']/1000:.3f}/{p['candidate']/1000:.3f} | {q['baseline']/1000:.3f}/{q['candidate']/1000:.3f} | {b['baseline']:g}/{a['baseline']:g} → {b['candidate']:g}/{a['candidate']:g} |")
for title,prefix in [('Fresh100','BenchmarkProductionBatch/Fresh/'),('Repeated hit/mixed cohorts','hit'),('Repeated empty-result cohorts','miss'),('Production range rejection and mixed controls','BenchmarkRedundantProductionMiss/')]:
 add('### '+title);add()
 if prefix=='hit':names=[n for n in counts if n.startswith('BenchmarkProductionBatch/Repeated/') and n.split('/')[2] in ['mixed','tiny','medium','broad']]
 elif prefix=='miss':names=[n for n in counts if n.startswith('BenchmarkProductionBatch/Repeated/') and n.split('/')[2] in ['zero','storezero','slotzero','intersectzero']]
 else:names=[n for n in counts if n.startswith(prefix)]
 table(sorted(names));add()
add('''## Independent no-match confirmation

Only the new independent six-sample series is used in the confirmation columns.
The initial series remains above. Positive means lower latency in the release.
These are exploratory tests; non-significance does not prove equivalence.

| Case | Release mean us | Main mean us | Delta | Rank p | Mean direction reproduced with p<.05 | p99.9 release/main us |
| --- | ---: | ---: | ---: | ---: | --- | ---: |''')
for name in sorted({k[0] for k in confirm if k[1]=='ns/op'}):
 x=confirm[name,'ns/op'];s=confirm_states[name,'ns/op'];q=confirm[name,'p99.9-ns/request'];initial=states[name,'ns/op'];same=s['state']=='slower' and initial['state']=='slower'
 add(f"| {name.replace('BenchmarkProductionBatch/','')} | {x['baseline']/1000:.3f} | {x['candidate']/1000:.3f} | {x['delta_percent']:+.2f}% | {s['p_two_sided']:.4f} | {'yes' if same else 'unresolved'} | {q['baseline']/1000:.3f}/{q['candidate']/1000:.3f} |")
add('''
## Build and rebuild memory

MB means 1,000,000 bytes. Go heap figures below subtract the already loaded
input, schema, builder and observer baseline (about 18.05 MB). Retained deltas
include one new index and the live reusable builder. Rebuild keeps the old
index alive throughout construction, then releases it before two full GCs.
Cold builds one index. Warm rebuild performs no forced GC between the first
and second builds. Clean rebuild performs two GCs before constructing the new
index. Source rows/IDs stay alive throughout and are excluded from the deltas.

The Go observer targets 1 ms; P1 scheduling yields larger actual gaps, recorded
in raw results. The end-of-build sample is included in every peak. No automatic
GC occurs during the measured build stages in these samples. RSS is sampled
externally every approximately 5 ms, with a 40 ms post-GC observation window.
RSS covers the entire process, including input, code and reserved resident
pages. It is not incremental index memory, and peaks are observed samples.

| Scenario | Peak additional Go heap release/main MB | Live additional heap after GC release/main MB | Allocated during stage release/main MB |
| --- | ---: | ---: | ---: |''')
for x in memory_summary:
 a,b=x['baseline'],x['candidate'];add(f"| {x['scenario']} | {a['peak_above_input_bytes']/1e6:.4f}/{b['peak_above_input_bytes']/1e6:.4f} | {a['retained_above_input_bytes']/1e6:.4f}/{b['retained_above_input_bytes']/1e6:.4f} | {a['stage_allocated_bytes']/1e6:.4f}/{b['stage_allocated_bytes']/1e6:.4f} |")
add()
add('''
The warm peak includes temporaries from the first build which have not yet been
collected. The clean-rebuild peak includes the still-live old index but removes
those dead temporaries before the second build. Allocated bytes are cumulative
traffic through the allocator, not a simultaneous memory peak. Cold versus
repeated retained deltas differ similarly on both versions; no cause-specific
optimization or cross-version memory reduction is inferred from this report.

| Scenario | Peak whole-process RSS release/main MB | Whole-process RSS after GC release/main MB | Peak RSS ranges release/main MB |
| --- | ---: | ---: | ---: |''')
for x in memory_summary:
 a,b=x['baseline'],x['candidate'];ar=a['rss_peak_range_bytes'];br=b['rss_peak_range_bytes'];add(f"| {x['scenario']} | {a['rss_peak_bytes']/1e6:.2f}/{b['rss_peak_bytes']/1e6:.2f} | {a['rss_after_gc_bytes']/1e6:.2f}/{b['rss_after_gc_bytes']/1e6:.2f} | {ar[0]/1e6:.2f}–{ar[1]/1e6:.2f} / {br[0]/1e6:.2f}–{br[1]/1e6:.2f} |")
add()
add(f"\nZero RSS exit-race observations ({zero_rss}) are retained in the raw logs but are not live-process samples. Post-GC RSS uses the last positive retained-stage sample. No timing or Go-heap samples are excluded. RSS movement changes direction between scenarios; do not interpret these process medians as a precise index-memory change.\n\n## Evidence\n\nSee [reproduction and raw data](experiments/release-main-20261207/README.md). Exact source/fixture/binary identities, all measurements, independent confirmation and sampling metadata are preserved. The private dump and executable binaries are excluded.")
text='\n'.join(out)+'\n';assert len(text.splitlines())<=500
(R/'report.md').write_text(text)
print('Report generated:',len(text.splitlines()),'lines; slower in both independent series:',len(slower))
