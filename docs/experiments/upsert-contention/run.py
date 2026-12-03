"""Compare public update/read contention on identical versioned workloads."""
import argparse
import json
import os
from pathlib import Path
import statistics
import subprocess


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("scan", type=Path)
    parser.add_argument("lookup", type=Path)
    parser.add_argument("--prepared", type=Path)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--iterations", type=int, default=20)
    args = parser.parse_args()
    args.output.mkdir(parents=True, exist_ok=True)
    env = dict(os.environ, GOMAXPROCS="4")
    binaries = {name: str(getattr(args, name).resolve()) for name in ("scan", "lookup")}
    if args.prepared:
        binaries["prepared"] = str(args.prepared.resolve())
    results = {}
    for mode in ("equality", "composite"):
        for size in (65536, 262144, 1048576):
            for batch in (1, 16):
                for load in ("isolated", "readers"):
                    case = f"{mode}/{size}/{batch}/{load}"
                    pattern = "^BenchmarkUpsertSearchContention$/" + "/".join(
                        f"^{part}$" for part in case.split("/"))
                    order = ("scan", "lookup", "lookup", "scan", "scan", "lookup")
                    for ordinal, name in enumerate(order):
                        text = subprocess.check_output(
                            [binaries[name], "-test.run=^TestContentionHistogramBoundsAndMerge$",
                             f"-test.bench={pattern}",
                             f"-test.benchtime={args.iterations}x", "-test.benchmem"],
                            env=env, text=True)
                        path = args.output / f"{case.replace('/', '-')}-{ordinal}-{name}.txt"
                        path.write_text(text)
                        for line in text.splitlines():
                            if line.startswith("BenchmarkUpsertSearchContention/"):
                                parts = line.split()
                                metrics = {parts[i + 1]: float(parts[i])
                                           for i in range(2, len(parts) - 1, 2)}
                                results.setdefault(case, {}).setdefault(name, []).append(metrics)
                    print(f"Completed {case}", flush=True)
                    (args.output / "samples.json").write_text(json.dumps(results, indent=2) + "\n")
    if args.prepared:
        # Focus the preparation experiment on the largest index and a 16-ID patch.
        for mode in ("equality", "composite"):
            for load in ("isolated", "readers"):
                case = f"{mode}/1048576/16/{load}"
                pattern = "^BenchmarkUpsertSearchContention$/" + "/".join(
                    f"^{part}$" for part in case.split("/"))
                for ordinal, name in enumerate(("lookup", "prepared", "prepared", "lookup",
                                               "lookup", "prepared")):
                    text = subprocess.check_output(
                        [binaries[name], "-test.run=^$", f"-test.bench={pattern}",
                         f"-test.benchtime={args.iterations}x", "-test.benchmem"],
                        env=env, text=True)
                    (args.output / f"prepare-{case.replace('/', '-')}-{ordinal}-{name}.txt").write_text(text)
                    for line in text.splitlines():
                        if line.startswith("BenchmarkUpsertSearchContention/"):
                            parts = line.split()
                            metrics = {parts[i + 1]: float(parts[i])
                                       for i in range(2, len(parts) - 1, 2)}
                            results.setdefault("prepare/" + case, {}).setdefault(name, []).append(metrics)
                print(f"Completed preparation {case}", flush=True)
    summary = {
        case: {name: {metric: statistics.median(row[metric] for row in samples)
                      for metric in samples[0]}
               for name, samples in versions.items()}
        for case, versions in results.items()
    }
    (args.output / "samples.json").write_text(json.dumps(results, indent=2) + "\n")
    (args.output / "summary.json").write_text(json.dumps(summary, indent=2) + "\n")


if __name__ == "__main__":
    main()
