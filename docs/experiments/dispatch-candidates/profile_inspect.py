#!/usr/bin/env python3
"""Record paired profile line listings and disassembly after timed runs finish."""
import argparse
import fcntl
import json
from pathlib import Path
import subprocess

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('pair', type=Path)
parser.add_argument('--profile', default='profile-focused')
parser.add_argument('--symbol', default='searchBatchGroup')
parser.add_argument('--list', default='batchEveryEmpty|searchBatchGroup')
args = parser.parse_args()
records = []
with open('/private/tmp/ruleix-benchmark.lock', 'a') as lock:
    fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
    for variant in ['baseline', 'candidate']:
        binary = args.pair / (variant + '.test')
        directory = args.pair / args.profile
        commands = [('lines', ['go', 'tool', 'pprof', '-list=' + args.list, str(binary), str(directory / (variant + '.cpu'))]),
                    ('assembly', ['go', 'tool', 'objdump', '-s', args.symbol, str(binary)])]
        for name, command in commands:
            result = subprocess.run(command, text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT, check=True)
            output = directory / (variant + '-' + name + '.txt')
            output.write_text(result.stdout)
            records.append({'command': command, 'output': output.name})
(directory / 'inspection.json').write_text(json.dumps(records, indent=2) + '\n')
