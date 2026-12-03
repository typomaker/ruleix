#!/usr/bin/env python3
"""Measure native inverse columns, alternating regular and shuffled slot order."""
import argparse
import json
import os
from pathlib import Path
import subprocess

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("binary", type=Path)
parser.add_argument("--size", type=int, default=5_000_000)
parser.add_argument("--samples", type=int, default=3)
parser.add_argument("--output", type=Path, required=True)
args = parser.parse_args()
if args.size < 256 or args.samples < 1:
    parser.error("size must be >=256 and samples must be positive")
args.output.mkdir(parents=True, exist_ok=True)
rows = []
for sample in range(args.samples):
    shapes = ["ordered", "shuffled"]
    if sample % 2:
        shapes.reverse()
    for shape in shapes:
        command = [str(args.binary.resolve()), "-test.run=^$",
                   "-test.bench=^BenchmarkResourceNativeMembershipCodec$",
                   "-test.benchtime=1x", "-test.benchmem"]
        env = dict(os.environ, GOMAXPROCS="4", RULEIX_RESOURCE_SIZE=str(args.size),
                   RULEIX_RESOURCE_SHUFFLE="1" if shape == "shuffled" else "0")
        result = subprocess.run(command, env=env, text=True, capture_output=True, check=True)
        (args.output / f"{shape}-{args.size}-{sample}.txt").write_text(result.stdout)
        for line in result.stdout.splitlines():
            if not line.startswith("BenchmarkResourceNativeMembershipCodec/"):
                continue
            fields = line.split()
            metrics = {fields[i + 1]: float(fields[i]) for i in range(2, len(fields), 2)}
            rows.append(dict(shape=shape, size=args.size, sample=sample, metrics=metrics))
        print(f"Completed {shape}/{args.size}/{sample}", flush=True)
(args.output / "samples.jsonl").write_text("".join(json.dumps(row) + "\n" for row in rows))
