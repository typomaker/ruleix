#!/usr/bin/env python3
"""Render the release comparison from preserved raw paired summaries."""
import argparse
import json
from pathlib import Path


def rows(root, label):
    return {r['benchmark'] + '|' + r['unit']: r
            for p in (root / label).glob('run-summary*.json') for r in json.loads(p.read_text())}


def latency(root, label):
    return {r['benchmark'] + '|' + r['unit']: r
            for r in json.loads((root / label / 'run-latency-significance.json').read_text())}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('evidence', type=Path)
    parser.add_argument('--output', type=Path, required=True)
    parser.add_argument('--data-output', type=Path)
    args = parser.parse_args()
    root = args.evidence
    selected, states, origin, counts = {}, {}, {}, {}
    plan = json.loads((root / 'iteration-plan.json').read_text())
    for count, names in plan['search'].items():
        label = 'search-' + count
        selected.update(rows(root, label))
        states.update(latency(root, label))
        for name in names:
            origin[name], counts[name] = label, int(count)
    assert len(origin) == 36
    # Retain all originals; use the predeclared longer confirmations for four controls.
    focus = rows(root, 'confirm-search')
    selected.update(focus)
    states.update(latency(root, 'confirm-search'))
    for key in focus:
        name = key.split('|')[0]
        origin[name], counts[name] = 'confirm-search', 100000
    data = dict(search=selected, latency=states, suites=origin, counts=counts,
                lifecycle={label: rows(root, label) for label in
                           ['build', 'build-cold', 'build-repeat', 'retained', 'confirm-retained']})
    if args.data_output:
        if args.data_output.exists():
            raise RuntimeError('Refusing to overwrite derived evidence')
        args.data_output.write_text(json.dumps(data) + '\n')
    out = []
    def add(text=''):
        out.extend(text.strip('\n').splitlines() if text else [''])
    add('''# Current production performance versus v0.10.1

On this original production snapshot, current main has small improvements for
100-condition requests, larger gains in some short nonempty cohorts, and no
established general Build or retained-index-memory improvement. This comparison
changes documentation and measurement tooling only; production source is frozen.

## Revisions and method

- Release: `v0.10.1`, `a859f9d15e8ff98575d0e7ae4bb2c77fb46491c4`.
- Current source: `3613a97386a00eb90d02dda94936d3329c5d91db`.
- Common public harness: the same `3613a97` fixture bytes on both binaries.
- Original dump: 96,630 rows, 1,447 distinct modifier IDs, 25,911 customers.
- Dump SHA256: `ad126179e389201fdacc5b2ab5ff202e76506340ee2d9b3f5207a96d14ec9472`.
- Apple M1 Max, Go 1.27.3, darwin/arm64, GOMAXPROCS=1, GOGC=100.
- Both revisions keep their own module files; these resolve to identical
  dependencies, including Roaring v2.26.0. No dependency substitution is made.

Six samples per binary use A/B/B/A/A/B twice, serialized under the shared lock.
Values below are medians of process means, not medians of individual requests.
Negative deltas mean lower time. Exploratory rank tests use p<0.05 without
multiplicity correction; unresolved movements do not establish equivalence.
Search counts target 150 ms/case with a 100,000-call primary ceiling. Lifecycle
counts and focused confirmations are explicit; no million-call run is needed.

Build, input generation and destination allocation are outside Search timing.
The shared harness normalizes GC after warmup/sample allocation and before the
timer. Search GC, destination reset and latency timestamps remain measured.
Fresh requests are unique within each run; Repeated uses the fixed bank and
finite short prefixes. Both use identical inputs on both versions. These are
stress distributions over production data, not live traffic frequencies.

The full scalar check covers 128 Fresh requests per cohort plus every Repeated
bank request at widths 0/1/5/15/100. Result order, duplicates, sentinel prefixes
and the bool return are checked independently; workload/result digests match.

## Search

Times and p99 are microseconds per public Search call. Allocation columns are
bytes/request and allocations/request, identical on both versions in every
measured Search case. Go rounds allocations/op; tiny amortized setup bytes can
coexist with a displayed zero allocations/op. `faster` is an exploratory label.
Rows marked `*` use separate 100,000-call confirmations; all originals remain
in the archived primary matrix.
''')
    def table(mode, modes, widths):
        add('| Cohort / conditions | Calls/sample | Release us | Main us | Delta | p99 release/main us | B/allocs, both | Verdict |')
        add('| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- |')
        for m in modes:
            for width in widths:
                name = f'BenchmarkProductionBatch/{mode}/{m}/{width}'
                x, p99 = selected[name+'|ns/op'], selected[name+'|p99-ns/request']
                b, alloc = selected[name+'|B/op'], selected[name+'|allocs/op']
                assert b['baseline'] == b['candidate'] and alloc['baseline'] == alloc['candidate']
                mark = '*' if origin[name] == 'confirm-search' else ''
                state = states[name+'|ns/op']['state']
                add(f"| {m}/{width}{mark} | {counts[name]:,} | {x['baseline']/1000:.3f} | "
                    f"{x['candidate']/1000:.3f} | {x['delta_percent']:+.2f}% | "
                    f"{p99['baseline']/1000:.3f}/{p99['candidate']/1000:.3f} | "
                    f"{b['candidate']:g}/{alloc['candidate']:g} | {state} |")
        add()
    add('### Fresh, 100 conditions\n')
    table('Fresh', ['mixed','tiny','medium','broad','zero','storezero','slotzero','intersectzero'], [100])
    add('### Repeated nonempty/mixed cohorts\n')
    table('Repeated', ['mixed','tiny','medium','broad'], [1,5,15,100])
    add('### Repeated empty-result controls\n')
    table('Repeated', ['zero','storezero','slotzero','intersectzero'], [1,5,15])
    add('''## Build and retained memory

Parsing the dump is excluded. The same builder is reused within each process.
`1x` captures its cold first Build; `3x` is the primary calibrated series;
`12x` checks sustained builds with temporary-buffer reuse. Pool/GC effects make
allocation bytes depend on count, so cold and repeated allocation totals must
not be conflated. Build values are milliseconds/index, allocation bytes are MB
(1 MB = 1,000,000 bytes), and all rows have six samples per version.
''')
    add('| Build series | Release ms | Main ms | Delta | Allocated MB release/main | Allocs release/main | Verdict |')
    add('| --- | ---: | ---: | ---: | ---: | ---: | --- |')
    for label, title in [('build-cold','Cold, 1x'),('build','Primary, 3x'),('build-repeat','Repeated, 12x')]:
        rr = rows(root, label)
        n='BenchmarkProductionDumpBuildProbe'
        x,b,a=(rr[n+'|'+u] for u in ['ns/op','B/op','allocs/op'])
        state=latency(root,label)[n+'|ns/op']['state']
        add(f"| {title} | {x['baseline']/1e6:.3f} | {x['candidate']/1e6:.3f} | "
            f"{x['delta_percent']:+.2f}% | {b['baseline']/1e6:.6f}/{b['candidate']/1e6:.6f} | "
            f"{a['baseline']:g}/{a['candidate']:g} | {state} |")
    add('''
The primary 3x Build improvement does not generalize to cold or sustained
builds: both focused timing comparisons are unresolved. Build uses two more
allocations per index out of approximately 46,000; this is a measured small
increase, not a claim that every metric is exactly unchanged.

Retained heap is measured after two GCs before and after building 12 indexes.
All indexes, source rows and IDs stay live through the final sample. The
increment excludes the source dump, index-holder slice and dead Build
temporaries. It is incremental Go heap/index after Build, not process RSS or
heap after warming Search caches.
''')
    add('| Retained series | Release bytes/index | Main bytes/index | Delta | Rank p |')
    add('| --- | ---: | ---: | ---: | ---: |')
    for label in ['retained','confirm-retained']:
        x=rows(root,label)['BenchmarkProductionDumpRetainedProbe|retained-B/index']
        z=next(z for z in json.loads((root/label/'run-size-significance.json').read_text()) if z['unit']=='retained-B/index')
        add(f"| {label} | {x['baseline']:,.1f} | {x['candidate']:,.1f} | {x['delta_percent']:+.4f}% | {z['p_two_sided']:.3f} |")
    add('''
Both measurements are approximately 2.58 MB/index. The first median difference
of about 935 bytes is unresolved and drops to 20 bytes in the separate repeat;
there is no established retained-memory reduction or material growth.

The memory probe also times Build while retaining all 12 indexes. Its means
were 147.792 -> 149.137 ms (+0.91%, p=0.015), then 147.786 -> 149.218 ms
(+0.97%, p=0.310). This distinct live-heap scenario and its positive samples
remain recorded; they do not justify a universal faster-Build claim.

## Follow-ups, profiles and limits

The primary broad/15 mean was +5.04%, unresolved; its 100,000-call repeat was
+0.57%, unresolved. Primary slotzero/1 +2.44% and tiny/1 +1.40% became +0.71%
and +0.54%, unresolved. The sole primary resolved Search slowdown was the
intersectzero/1 p99.9 (+1.40%, p=0.041); its longer repeat was +0.62%, p=0.258.
No confirmed Search slowdown remains after these controls. Tail metrics,
especially p99.9, are exploratory and do not establish a production SLA.

Paired CPU and allocation profiles exist for 8 ordinary builds and 12 retained
builds. Unfiltered profiles also include loading/setup and must not be read as
pure Build timings. Build-focused views show insertion, Roaring binary searches
and equality-index/class construction as major components on both versions.
Sampled allocation profiles cannot resolve two extra small allocations exactly;
benchmark allocation counters are authoritative. No production optimization is
accepted/rejected or implementation modified by this reporting task.

## Evidence and reproduction

The runner is [run.py](experiments/release-v0101-compare/run.py); exact immutable
source/common-fixture hashes and compiler commands are in
[prepared.json](experiments/release-v0101-compare/evidence/prepared.json).
[comparison.json](experiments/release-v0101-compare/evidence/comparison.json)
contains all selected numeric results and links them to primary/focused suites.
The [evidence index](experiments/release-v0101-compare/README.md) records commands,
verification, negative samples and the required private dump hash. Raw production
rows and executable binaries are excluded from the archived evidence.
''')
    formatted=[]
    for line in out:
        previous=formatted[-1] if formatted else ''
        table_boundary=(line.startswith('|') != previous.startswith('|')) and line and previous
        if (table_boundary or (previous.startswith('#') and line)) and previous:
            formatted.append('')
        formatted.append(line)
    text='\n'.join(formatted)+'\n'
    assert len(text.splitlines())<=500
    args.output.write_text(text)


if __name__ == '__main__':
    main()
