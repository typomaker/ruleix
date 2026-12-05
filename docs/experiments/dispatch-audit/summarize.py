#!/usr/bin/env python3
"""Summarize accepted paired suites, excluding calibration and profile timings."""
import argparse
import json
from pathlib import Path

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('source', type=Path)
parser.add_argument('output', type=Path)
args = parser.parse_args()
lines = ['# Dispatch ablation results', '',
         'Default Typed versus one temporary ablation, same source and common fixture.',
         'Median of six process means per variant; negative delta favors the ablation.',
         'Calibration/profile timings excluded. Raw metrics include tails for production only.',
         'Synthetic unique keys are unique within a repeated request; see the fixture.', '',
         '| Ablation | Case | Calls/sample | Default ns | Alternative ns | Delta | B/op | Allocations |',
         '| --- | --- | ---: | ---: | ---: | ---: | --- | --- |']
for pair in sorted(args.source.glob('v2-*')):
    for path in sorted(pair.glob('*/run-summary.json')):
        if path.parent.name.startswith('profile'):
            continue
        metadata = json.loads((path.parent / 'metadata.json').read_text())
        rows = json.loads(path.read_text())
        by_key = {(r['benchmark'], r['unit']): r for r in rows}
        for row in rows:
            if row['unit'] != 'ns/op':
                continue
            name = row['benchmark']
            b = by_key[(name, 'B/op')]
            a = by_key[(name, 'allocs/op')]
            case = name.replace('BenchmarkDispatchAudit/', '').replace('BenchmarkProductionBatch/', 'Production/')
            lines.append(f"| {pair.name[3:]} | {case} | {metadata['iterations']} | {row['baseline']:g} | "
                         f"{row['candidate']:g} | {row['delta_percent']:+.2f}% | "
                         f"{b['baseline']:g} → {b['candidate']:g} | {a['baseline']:g} → {a['candidate']:g} |")
args.output.write_text('\n'.join(lines) + '\n')
