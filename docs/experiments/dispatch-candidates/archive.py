#!/usr/bin/env python3
"""Archive candidate evidence without executables, source copies or private input."""
import argparse
import gzip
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
for source in sorted(args.source.rglob('*')):
    if not source.is_file():
        continue
    relative = source.relative_to(args.source)
    if any(part in {'snapshot', 'baseline-src', 'candidate-src'} for part in relative.parts):
        continue
    if source.suffix not in {'.txt', '.json', '.cpu', '.mem', '.out'} or source.name.endswith('progress.txt'):
        continue
    destination = args.destination / relative
    destination.parent.mkdir(parents=True, exist_ok=True)
    if source.suffix == '.out':
        destination = destination.with_suffix('.out.gz')
        destination.write_bytes(gzip.compress(source.read_bytes(), mtime=0))
    elif source.suffix in {'.cpu', '.mem'}:
        shutil.copyfile(source, destination)
    else:
        text = '\n'.join(line.rstrip() for line in source.read_text().expandtabs(4).splitlines()).rstrip() + '\n'
        if source.suffix == '.json' and len(text.splitlines()) > 480:
            text = json.dumps(json.loads(text)) + '\n'
        if len(text.splitlines()) > 500:
            lines = text.splitlines(True)
            for i in range(0, len(lines), 480):
                part = destination.with_name(destination.stem + '.part' + str(i // 480 + 1) + destination.suffix)
                part.write_text(''.join(lines[i:i + 480]).rstrip() + '\n')
                records.append({'path': str(part.relative_to(args.destination)),
                    'source_sha256': hashlib.sha256(source.read_bytes()).hexdigest(),
                    'source_lines': [i + 1, min(i + 480, len(lines))],
                    'archive_sha256': hashlib.sha256(part.read_bytes()).hexdigest()})
            continue
        destination.write_text(text)
    records.append({'path': str(destination.relative_to(args.destination)),
                    'source_sha256': hashlib.sha256(source.read_bytes()).hexdigest(),
                    'archive_sha256': hashlib.sha256(destination.read_bytes()).hexdigest()})
(args.destination / 'archive.json').write_text(json.dumps({
    'excluded': 'Production dump, executable binaries, source trees, unrelated user work.',
    'normalization': 'Text whitespace normalized; long JSON compacted; long text split at 480 lines; raw coverage gzipped; CPU/memory profiles copied unchanged.',
    'files': records,
}) + '\n')
print('Archived', len(records), 'candidate files')
