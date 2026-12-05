#!/usr/bin/env python3
"""Archive only bounded audit evidence; exclude inputs, binaries and source trees."""
import argparse
import hashlib
import json
from pathlib import Path
import shutil

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('source', type=Path)
parser.add_argument('destination', type=Path)
args = parser.parse_args()
args.destination.mkdir(parents=True, exist_ok=True)
records = []
for pair in sorted(args.source.glob('v2-*')):
    for source in sorted(pair.rglob('*')):
        if not source.is_file():
            continue
        relative = source.relative_to(pair)
        if relative.parts[0] in {'baseline-src', 'candidate-src'}:
            continue
        if source.suffix not in {'.txt', '.json', '.patch', '.cpu', '.mem'}:
            continue
        destination = args.destination / pair.name / relative
        destination.parent.mkdir(parents=True, exist_ok=True)
        if source.suffix == '.patch':
            destination = destination.with_suffix('.patch.json')
            destination.write_text(json.dumps({'format': 'Exact unified diff; decode patch before applying.', 'patch': source.read_text()}) + '\n')
        elif source.suffix in {'.cpu', '.mem'}:
            shutil.copyfile(source, destination)
        else:
            text = '\n'.join(line.rstrip() for line in source.read_text().expandtabs(4).splitlines()) + '\n'
            if source.suffix == '.json' and len(text.splitlines()) > 480:
                text = json.dumps(json.loads(text)) + '\n'
            if len(text.splitlines()) > 500:
                raise RuntimeError('Unbounded evidence: ' + str(source))
            destination.write_text(text)
        records.append({'path': str(destination.relative_to(args.destination)),
                        'source_sha256': hashlib.sha256(source.read_bytes()).hexdigest(),
                        'archive_sha256': hashlib.sha256(destination.read_bytes()).hexdigest()})
verification = args.destination / 'verification'
verification.mkdir(exist_ok=True)
for name in ['tests.txt', 'vet.txt', 'lint.txt', 'tokens.json', 'route-facts.json', 'plan.json']:
    source = args.source / name
    if not source.exists():
        raise RuntimeError('Missing verification: ' + name)
    text = '\n'.join(line.rstrip() for line in source.read_text().expandtabs(4).splitlines()) + '\n'
    if name.endswith('.json') and len(text.splitlines()) > 480:
        text = json.dumps(json.loads(text)) + '\n'
    if len(text.splitlines()) > 500:
        raise RuntimeError('Unbounded verification: ' + name)
    (verification / name).write_text(text)
(args.destination / 'archive.json').write_text(json.dumps({
    'normalization': 'Text tabs expanded; whitespace trimmed; long JSON compacted. Exact source patches encoded losslessly as JSON strings. Numeric samples unchanged.',
    'excluded': 'Original production input, binaries, archived sources and unrelated staged user changes.',
    'files': records,
}) + '\n')
print('Archived', len(records), 'measurement files')
