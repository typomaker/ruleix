"""Compare one production update leaf with interleaved before/after processes."""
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
parser.add_argument("--batch", type=int, choices=(1, 16, 256), default=16)
parser.add_argument("--operation", choices=("changed", "unchanged", "delete-cycle"), default="changed")
parser.add_argument("--load", choices=("readers", "isolated"), default="readers")
parser.add_argument("--iterations", type=int, default=20)
parser.add_argument("--samples", type=int, default=3)
parser.add_argument("--probe", action="store_true")
parser.add_argument("--benchmark", default="BenchmarkResourceProductionContention",
                    choices=("BenchmarkResourceProductionContention", "BenchmarkResourceProductionNoGCContention"))
parser.add_argument("--output", type=Path, required=True)
args = parser.parse_args()
if args.size < 256 or args.iterations < 1 or args.samples < 1:
    parser.error("size must be >=256; iterations and samples must be positive")
args.output.mkdir(parents=True, exist_ok=True)
case = f"{args.size}/{args.batch}/{args.operation}/{args.load}"
pattern = "^" + args.benchmark + "$/" + "/".join("^" + part + "$" for part in case.split("/"))
env = dict(os.environ, GOMAXPROCS="4", RULEIX_RESOURCE_SIZE=str(args.size))
env["RULEIX_RESOURCE_REQUIRE_PROBE"] = "1" if args.probe else "0"
records = []
for sample in range(args.samples):
    versions = ["before", "after"] if sample % 2 == 0 else ["after", "before"]
    for version in versions:
        command = [str(getattr(args, version).resolve()), "-test.run=^$",
                   "-test.bench=" + pattern, f"-test.benchtime={args.iterations}x", "-test.benchmem"]
        output = subprocess.check_output(command, env=env, text=True)
        (args.output / f"{sample}-{version}.txt").write_text(output)
        for line in output.splitlines():
            if not line.startswith(args.benchmark + "/"):
                continue
            fields = line.split()
            metrics = {fields[i + 1]: float(fields[i]) for i in range(2, len(fields), 2)}
            records.append(dict(version=version, sample=sample, case=case, metrics=metrics))
        (args.output / "samples.jsonl").write_text("".join(json.dumps(row) + "\n" for row in records))
        print(f"Completed {case} {sample}/{version}", flush=True)
summary = {}
for version in ("before", "after"):
    rows = [row["metrics"] for row in records if row["version"] == version]
    keys = set().union(*(row.keys() for row in rows))
    summary[version] = {key: statistics.median(row[key] for row in rows if key in row) for key in keys}
(args.output / "summary.json").write_text(json.dumps(summary, indent=2) + "\n")
