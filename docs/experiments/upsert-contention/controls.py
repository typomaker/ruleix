"""Compare idle public Search and mutable-index memory controls."""
import argparse
import json
import os
from pathlib import Path
import statistics
import subprocess


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("lookup", type=Path)
    parser.add_argument("candidate", type=Path)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    args.output.mkdir(parents=True, exist_ok=True)
    records = {}
    cases = (
        ("search", "^BenchmarkSyncPublicSearch$|^BenchmarkSyncCompactPublicSearch$", "200ms"),
        ("retained", "^BenchmarkSyncRetained$", "5x"),
        ("peak", "^BenchmarkSyncRefreshPeak$|^BenchmarkSyncCompactRefreshPeak$", "1x"),
    )
    for kind, bench, duration in cases:
        for ordinal, version in enumerate(("lookup", "candidate", "candidate", "lookup", "lookup", "candidate")):
            binary = str(getattr(args, version).resolve())
            text = subprocess.check_output(
                [binary, "-test.run=^$", "-test.bench=" + bench,
                 "-test.benchtime=" + duration, "-test.benchmem"],
                env=dict(os.environ, GOMAXPROCS="1"), text=True)
            (args.output / f"{kind}-{ordinal}-{version}.txt").write_text(text)
            for line in text.splitlines():
                if not line.startswith("Benchmark"):
                    continue
                words = line.split()
                name = words[0].removesuffix("-1")
                metrics = {words[i + 1]: float(words[i]) for i in range(2, len(words) - 1, 2)}
                records.setdefault(name, {}).setdefault(version, []).append(metrics)
            print(kind, ordinal, version, flush=True)
            (args.output / "samples.json").write_text(json.dumps(records, indent=2) + "\n")
    summary = {
        name: {version: {key: statistics.median(sample[key] for sample in samples if key in sample)
                         for key in set().union(*(sample.keys() for sample in samples))}
               for version, samples in versions.items()}
        for name, versions in records.items()
    }
    (args.output / "summary.json").write_text(json.dumps(summary, indent=2) + "\n")


if __name__ == "__main__":
    main()
