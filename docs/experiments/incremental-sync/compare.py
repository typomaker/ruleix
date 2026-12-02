"""Interleave identically configured baseline and candidate benchmark binaries."""
import argparse
import json
import os
from pathlib import Path
import statistics
import subprocess


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("baseline", type=Path)
    parser.add_argument("candidate", type=Path)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    args.output.mkdir(parents=True, exist_ok=True)
    env = dict(os.environ, GOMAXPROCS="1")
    binaries = {name: str(getattr(args, name).resolve()) for name in ("baseline", "candidate")}
    rows = {}
    for name, binary in binaries.items():
        text = subprocess.check_output(
            [binary, "-test.run=^TestSyncComparisonDigest$", "-test.v"], env=env, text=True)
        (args.output / f"{name}-digest.txt").write_text(text)
    for probe, duration, pattern in (
        ("search", "200ms", "^BenchmarkSyncPublicSearch$"),
        ("compact-search", "300ms", "^BenchmarkSyncCompactPublicSearch$"),
        ("retained", "5x", "^BenchmarkSyncRetained$"),
        ("peak", "1x", "^BenchmarkSyncRefreshPeak$"),
        ("compact-peak", "1x", "^BenchmarkSyncCompactRefreshPeak$"),
    ):
        for ordinal, name in enumerate(("baseline", "candidate", "candidate", "baseline",
                                        "baseline", "candidate")):
            text = subprocess.check_output(
                [binaries[name], "-test.run=^$", f"-test.bench={pattern}",
                 f"-test.benchtime={duration}", "-test.benchmem"], env=env, text=True)
            (args.output / f"{probe}-{ordinal}-{name}.txt").write_text(text)
            for line in text.splitlines():
                if not line.startswith("Benchmark"):
                    continue
                parts = line.split()
                metrics = {}
                for unit in ("ns/op", "B/op", "allocs/op", "retained-B/index", "peak-extra-B/refresh"):
                    if unit in parts:
                        metrics[unit] = float(parts[parts.index(unit) - 1])
                rows.setdefault(parts[0], {}).setdefault(name, []).append(metrics)
            print(f"Completed {probe} {ordinal}: {name}", flush=True)
    summary = {
        case: {name: {metric: statistics.median(row[metric] for row in samples)
                      for metric in samples[0]}
               for name, samples in revisions.items()}
        for case, revisions in rows.items()
    }
    (args.output / "summary.json").write_text(json.dumps(summary, indent=2) + "\n")


if __name__ == "__main__":
    main()
