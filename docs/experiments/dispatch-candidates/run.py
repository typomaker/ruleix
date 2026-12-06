#!/usr/bin/env python3
"""Compare a parent revision with an immutable pre-commit production snapshot."""
import argparse
import difflib
import importlib.util
import json
from pathlib import Path
import shutil
import sys

control = argparse.ArgumentParser(add_help=False)
control.add_argument('--snapshot', type=Path)
control.add_argument('--native-fixture', type=Path)
options, remaining = control.parse_known_args()
sys.argv = [sys.argv[0], *remaining]
source = Path(__file__).resolve().parents[1] / 'public-production' / 'run.py'
spec = importlib.util.spec_from_file_location('public_runner', source)
runner = importlib.util.module_from_spec(spec)
spec.loader.exec_module(runner)
runner.FIXTURES += ['dispatch_audit_test.go']
original_run, original_prepare = runner.run, runner.prepare


def run(command, target, env):
    if command[:2] == ['go', '-C'] and '-c' in command:
        directory = Path(command[2])
        if directory.name == 'candidate-src':
            if not options.snapshot:
                raise RuntimeError('Preparation requires --snapshot')
            for path in directory.glob('*.go'):
                if not path.name.endswith('_test.go'):
                    path.unlink()
            for path in options.snapshot.glob('*.go'):
                shutil.copyfile(path, directory / path.name)
        # Diagnostic test references old private strategy APIs. Exclude it from
        # both timed builds; the shared public benchmark/scalar body is unchanged.
        fixture = directory / 'dispatch_audit_test.go'
        text = fixture.read_text().split('// The opt-in record describes actual dispatch')[0]
        text = text.replace('\t"encoding/json"\n', '').replace('\t"os"\n', '')
        fixture.write_text(text)
        if options.native_fixture:
            shutil.copyfile(options.native_fixture, directory / options.native_fixture.name)
    if '-test.run=^TestProduction' in command:
        command = ['-test.run=^Test(Production|DispatchAudit|NativeCaptureScalar|OrderedAllCaptureScalar)' if x == '-test.run=^TestProduction' else x for x in command]
    return original_run(command, target, env)


def prepare(args, env):
    if args.baseline != args.candidate:
        raise RuntimeError('Use the same parent revision; candidate comes from the explicit snapshot')
    digest = runner.digest
    runner.digest = lambda p: digest(p) if p.exists() else None
    try:
        original_prepare(args, env)
    finally:
        runner.digest = digest
    path = args.output / 'prepared.json'
    metadata = json.loads(path.read_text())
    fixture = 'dispatch_audit_test.go'
    assert (args.output / 'baseline-src' / fixture).read_bytes() == (args.output / 'candidate-src' / fixture).read_bytes()
    metadata['original_fixture_sha256'] = dict(metadata['fixture_sha256'])
    if options.native_fixture:
        name = options.native_fixture.name
        before, after = args.output / 'baseline-src' / name, args.output / 'candidate-src' / name
        assert before.read_bytes() == after.read_bytes() == options.native_fixture.read_bytes()
        metadata['fixture_sha256'][name] = runner.digest(before)
        metadata['native_fixture'] = {'path': str(options.native_fixture.resolve()), 'sha256': runner.digest(before)}
    metadata['fixture_sha256'][fixture] = runner.digest(args.output / 'baseline-src' / fixture)
    for variant in ['baseline', 'candidate']:
        metadata[variant]['production_sha256'] = {p.name: runner.digest(p) for p in (args.output / (variant + '-src')).glob('*.go') if not p.name.endswith('_test.go')}
    patches = []
    names = set(metadata['baseline']['production_sha256']) | set(metadata['candidate']['production_sha256'])
    for name in sorted(names):
        before, after = args.output / 'baseline-src' / name, args.output / 'candidate-src' / name
        old, new = before.read_text() if before.exists() else '', after.read_text() if after.exists() else ''
        patches.extend(difflib.unified_diff(old.splitlines(True), new.splitlines(True), fromfile='Parent/' + name, tofile='Snapshot/' + name))
    runner.write_json(args.output / 'source.patch.json', {'patch': ''.join(patches)})
    metadata['candidate_snapshot'] = {'path': str(options.snapshot.resolve()),
        'identity': json.loads((options.snapshot / 'identity.json').read_text()),
        'fixture_projection': 'Remove untimed private route-facts test and its imports on BOTH sides; public benchmark/scalar bodies unchanged.',
        'entry': 'Public Index.Search only; no timed private bridge or SearchOne.'}
    runner.write_json(path, metadata)


runner.run, runner.prepare = run, prepare
if 'measure' in sys.argv:
    if not any(x == '--iterations' or x.startswith('--iterations=') for x in sys.argv):
        sys.argv += ['--iterations', '20000']
    if not any(x == '--cycles' or x.startswith('--cycles=') for x in sys.argv):
        sys.argv += ['--cycles', '2']
runner.main()
