#!/usr/bin/env python3
"""Compare immutable release/main binaries with one public production harness."""
# M1 Max, Go 1.27.3, P1/GOGC100, six pairs: mixed Fresh/100
# 14.5805 -> 14.4235 us; cold Build 152.915 -> 152.764 ms;
# retained heap approximately 2.58 MB/index on both. See the focused report.
import argparse
import fcntl
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import re
import subprocess
import sys

sys.dont_write_bytecode = True

HERE = Path(__file__).resolve().parent
REPO = HERE.parents[2]
PUBLIC = HERE.parent / 'public-production' / 'run.py'
BASELINE = 'a859f9d15e8ff98575d0e7ae4bb2c77fb46491c4'
CANDIDATE = '3613a97386a00eb90d02dda94936d3329c5d91db'
HARNESS = CANDIDATE
ORDER = ['baseline', 'candidate', 'candidate', 'baseline', 'baseline', 'candidate'] * 2


def load_module(name, path):
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


public = load_module('public_release_runner', PUBLIC)


def pattern(names):
    return '|'.join('^' + re.escape(n).replace('/', '$/^') + '$' for n in names)


def selection():
    names = [f'BenchmarkProductionBatch/Fresh/{m}/100' for m in
             ['mixed', 'tiny', 'medium', 'broad', 'zero', 'storezero', 'slotzero', 'intersectzero']]
    names += [f'BenchmarkProductionBatch/Repeated/{m}/{n}' for m in
              ['mixed', 'tiny', 'medium', 'broad'] for n in [1, 5, 15, 100]]
    names += [f'BenchmarkProductionBatch/Repeated/{m}/{n}' for m in
              ['zero', 'storezero', 'slotzero', 'intersectzero'] for n in [1, 5, 15]]
    return names


def environment(dump):
    if public.digest(dump) != public.EXPECTED_DUMP:
        raise RuntimeError('The original production dump is required')
    return dict(os.environ, GOMAXPROCS='1', GOGC='100', RULEIX_PRODUCTION_DUMP=str(dump))


def verify_prepared(root):
    meta = json.loads((root / 'prepared.json').read_text())
    assert meta['baseline']['revision'] == BASELINE
    assert meta['candidate']['revision'] == CANDIDATE
    for v in ['baseline', 'candidate']:
        assert public.digest(root / (v + '.test')) == meta[v]['binary_sha256']
        for name, sha in meta['fixture_sha256'].items():
            assert public.digest(root / (v + '-src') / name) == sha
    return meta


def summarize(directory):
    subprocess.run(['python3', '-B', str(HERE.parent / 'cardinality-work/summarize.py'),
                    str(directory), 'run'], check=True)
    subprocess.run(['python3', '-B', str(HERE.parent / 'public-production/significance.py'),
                    str(directory)], check=True)
    rank = load_module('release_rank', HERE.parent / 'cardinality-work/significance.py')
    sizes = []
    for path in directory.glob('run-summary*.json'):
        for row in json.loads(path.read_text()):
            if row['unit'] not in ['B/op', 'allocs/op', 'retained-B/index']:
                continue
            a, b = row['samples']['baseline'], row['samples']['candidate']
            p = rank.rank_pvalue(a, b)
            state = 'not resolved'
            if len(a) == len(b) == 6 and p < .05 and row['delta_percent']:
                state = 'higher' if row['delta_percent'] > 0 else 'lower'
            sizes.append(dict(benchmark=row['benchmark'], unit=row['unit'],
                              delta_percent=row['delta_percent'], p_two_sided=p, state=state))
    public.write_json(directory / 'run-size-significance.json', sizes)


def measure(root, dump, label, n, names):
    subprocess.run(['python3', '-B', str(PUBLIC), 'measure', '--output', str(root),
                    '--dump', str(dump), '--suite', 'review', '--cycles', '2',
                    '--label', label, '--iterations', str(n), '--pattern', pattern(names)], check=True)
    summarize(root / label)


def calibrate(root, env):
    pilot = root / 'pilot'
    pilot.mkdir()
    times, records = {}, []
    names = selection()
    with open('/private/tmp/ruleix-benchmark.lock', 'a') as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        for kind, count, cases in [('search', 100, names),
                                   ('build', 1, ['BenchmarkProductionDumpBuildProbe'])]:
            for v in ['baseline', 'candidate']:
                output = pilot / (kind + '-' + v + '.txt')
                cmd = [str(root / (v + '.test')), '-test.run=^$', '-test.bench=' + pattern(cases),
                       '-test.benchtime=' + str(count) + 'x', '-test.cpu=1', '-test.benchmem']
                records.append(public.run(cmd, output, env))
                for line in output.read_text().splitlines():
                    p = line.split()
                    if p and p[0].startswith('Benchmark') and len(p) > 3:
                        name = re.sub(r'-\d+$', '', p[0])
                        times[name] = max(times.get(name, 0), float(p[2]))
    public.write_json(pilot / 'metadata.json', dict(purpose='Calibration only; excluded from acceptance',
                                                  runs=records, max_ns=times))
    groups = {}
    counts = [100, 200, 500, 1000, 2000, 5000, 10000, 20000, 50000, 100000]
    for name in names:
        target = max(100, min(100000, int(150000000 / times[name])))
        n = max(x for x in counts if x <= target)
        groups.setdefault(n, []).append(name)
    build_target = 750000000 / times['BenchmarkProductionDumpBuildProbe']
    build_n = max([3] + [x for x in [5, 8, 12] if x <= build_target])
    plan = dict(search=groups, build=build_n, retained=12,
                rationale='Search targets 150 ms, cap 100k; Build targets 750 ms, 3–12 builds; '
                          '12 live indexes amortize retained-heap noise. Both binaries use the same counts.')
    public.write_json(root / 'iteration-plan.json', plan)
    return groups, build_n


def profile(root, dump, label, n, name):
    env = environment(dump)
    directory = root / label
    directory.mkdir()
    meta = verify_prepared(root)
    records = []
    with open('/private/tmp/ruleix-benchmark.lock', 'a') as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        for v in ['baseline', 'candidate']:
            binary = root / (v + '.test')
            cmd = [str(binary), '-test.run=^$', '-test.bench=' + pattern([name]),
                   '-test.benchtime=' + str(n) + 'x', '-test.cpu=1', '-test.benchmem',
                   '-test.cpuprofile=' + str(directory / (v + '.cpu')),
                   '-test.memprofile=' + str(directory / (v + '.mem'))]
            records.append(public.run(cmd, directory / (v + '.txt'), env))
            for kind, flags, suffix in [('cpu', ['-top', '-nodecount=35'], 'cpu'),
                                        ('alloc-space', ['-top', '-alloc_space', '-nodecount=35'], 'mem'),
                                        ('alloc-objects', ['-top', '-alloc_objects', '-nodecount=35'], 'mem'),
                                        ('cpu-build', ['-top', '-nodecount=35', '-focus=\\)\\.Build'], 'cpu'),
                                        ('alloc-space-build', ['-top', '-alloc_space', '-nodecount=35', '-focus=\\)\\.Build'], 'mem')]:
                records.append(public.run(['go', 'tool', 'pprof', *flags, str(binary),
                                           str(directory / (v + '.' + suffix))],
                                          directory / (v + '-' + kind + '.txt'), env))
    public.write_json(directory / 'metadata.json', dict(purpose='Diagnostic profiles, not acceptance timings',
                                                       prepared=meta, iterations=n, benchmark=name, runs=records))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('phase', choices=['prepare', 'measure', 'review', 'profile'])
    parser.add_argument('root', type=Path)
    parser.add_argument('--dump', type=Path, default=REPO / '.codex/data/production-dump.json')
    parser.add_argument('--label', default='profile-build')
    parser.add_argument('--iterations', type=int, default=8)
    parser.add_argument('--benchmark', default='BenchmarkProductionDumpBuildProbe')
    parser.add_argument('--case', action='append', help='Exact benchmark path; repeat for a focused review')
    args = parser.parse_args()
    root, dump = args.root.resolve(), args.dump.resolve()
    if args.phase == 'prepare':
        subprocess.run(['python3', '-B', str(PUBLIC), 'prepare', '--output', str(root),
                        '--baseline', BASELINE, '--candidate', CANDIDATE, '--harness', HARNESS], check=True)
        return
    env = environment(dump)
    verify_prepared(root)
    if args.phase == 'review':
        if not args.case:
            parser.error('review requires at least one --case')
        measure(root, dump, args.label, args.iterations, args.case)
        return
    if args.phase == 'profile':
        profile(root, dump, args.label, args.iterations, args.benchmark)
        return
    public.write_json(root / 'selection.json', selection())
    groups, build_n = calibrate(root, env)
    for n, names in groups.items():
        measure(root, dump, 'search-' + str(n), n, names)
    measure(root, dump, 'build', build_n, ['BenchmarkProductionDumpBuildProbe'])
    measure(root, dump, 'retained', 12, ['BenchmarkProductionDumpRetainedProbe'])
    print('RELEASE COMPARISON COMPLETE', flush=True)


if __name__ == '__main__':
    main()
