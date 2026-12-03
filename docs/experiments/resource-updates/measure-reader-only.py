"""Compare long production Search without a writer, with bounded GC controls."""
import argparse
import json
import os
from pathlib import Path
import statistics
import subprocess

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("before", type=Path)
parser.add_argument("after", type=Path)
parser.add_argument("--size", type=int, default=5_000_000)
parser.add_argument("--samples", type=int, default=3)
parser.add_argument("--shuffle", action="store_true", help="paired PCG(17,29) fixture shuffle")
parser.add_argument("--mode", action="append", choices=("default", "nogc", "released"))
parser.add_argument("--output", type=Path, required=True)
args = parser.parse_args()
if args.size < 256 or args.samples < 1:
    parser.error("size must be >=256 and samples must be positive")
args.output.mkdir(parents=True, exist_ok=True)
records = []
for mode in args.mode or ("default", "nogc", "released"):
    for sample in range(args.samples):
        versions = ["before", "after"] if sample % 2 == 0 else ["after", "before"]
        for version in versions:
            pattern = f"^BenchmarkResourceProductionSearchOnly$/^{args.size}$/^{mode}$"
            command = [str(getattr(args, version).resolve()), "-test.run=^$",
                       "-test.bench=" + pattern, "-test.benchtime=1x", "-test.benchmem"]
            env = dict(os.environ, GOMAXPROCS="4", RULEIX_RESOURCE_SIZE=str(args.size),
                       RULEIX_RESOURCE_SHUFFLE="1" if args.shuffle else "0")
            output = subprocess.check_output(command, env=env, text=True)
            (args.output / f"{mode}-{sample}-{version}.txt").write_text(output)
            selected = [line for line in output.splitlines()
                        if line.startswith("BenchmarkResourceProductionSearchOnly/")]
            if len(selected) != 1:
                raise RuntimeError("expected exactly one reader-only benchmark leaf")
            fields = selected[0].split()
            metrics = {fields[i + 1]: float(fields[i]) for i in range(2, len(fields), 2)}
            records.append(dict(mode=mode, sample=sample, version=version, metrics=metrics))
            (args.output / "samples.jsonl").write_text("".join(json.dumps(r) + "\n" for r in records))
            print(f"Completed {mode}/{sample}/{version}", flush=True)
summary = {}
for mode in args.mode or ("default", "nogc", "released"):
    summary[mode] = {}
    for version in ("before", "after"):
        rows = [r["metrics"] for r in records if r["mode"] == mode and r["version"] == version]
        summary[mode][version] = {key: statistics.median(r[key] for r in rows) for key in rows[0]}
(args.output / "summary.json").write_text(json.dumps(summary, indent=2) + "\n")
