"""Recheck small apparent idle Search slowdowns with six one-second samples."""
import argparse
import json
import itertools
import os
from pathlib import Path
import statistics
import subprocess


def rank_sum_p(lookup, candidate):
    """Two-sided exact permutation rank-sum test, including tied ranks."""
    values = lookup + candidate
    n = len(lookup)
    ranks = [sum(x < y for x in values) + (sum(x == y for x in values) + 1) / 2
             for y in values]
    center = n * (len(values) + 1) / 2
    observed = abs(sum(ranks[:n]) - center)
    distances = [abs(sum(ranks[i] for i in selection) - center)
                 for selection in itertools.combinations(range(len(values)), n)]
    return sum(distance >= observed for distance in distances) / len(distances)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("lookup", type=Path)
    parser.add_argument("candidate", type=Path)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--case", action="append", dest="cases")
    args = parser.parse_args()
    args.output.mkdir(parents=True, exist_ok=True)
    cases = args.cases or (
        "BenchmarkSyncCompactPublicSearch/one",
        "BenchmarkSyncCompactPublicSearch/shuffled",
        "BenchmarkSyncPublicSearch/between/16",
        "BenchmarkSyncPublicSearch/composite/1",
        "BenchmarkSyncPublicSearch/composite/100",
    )
    records = {}
    for case in cases:
        pattern = "/".join("^" + part + "$" for part in case.split("/"))
        order = ("lookup", "candidate", "candidate", "lookup", "lookup", "candidate") * 2
        for ordinal, version in enumerate(order):
            binary = str(getattr(args, version).resolve())
            text = subprocess.check_output(
                [binary, "-test.run=^$", "-test.bench=" + pattern,
                 "-test.benchtime=1s", "-test.benchmem"],
                env=dict(os.environ, GOMAXPROCS="1"), text=True)
            (args.output / f"{case.replace('/', '-')}-{ordinal}-{version}.txt").write_text(text)
            for line in text.splitlines():
                if line.startswith("Benchmark"):
                    words = line.split()
                    metrics = {words[i + 1]: float(words[i]) for i in range(2, len(words) - 1, 2)}
                    records.setdefault(case, {}).setdefault(version, []).append(metrics)
            (args.output / "samples.json").write_text(json.dumps(records, indent=2) + "\n")
            print(case, ordinal, version, flush=True)
    summary = {
        name: {version: {key: statistics.median(sample[key] for sample in samples)
                         for key in samples[0]}
               for version, samples in versions.items()}
        for name, versions in records.items()
    }
    for case, versions in records.items():
        summary[case]["rank-sum-p"] = rank_sum_p(
            [row["ns/op"] for row in versions["lookup"]],
            [row["ns/op"] for row in versions["candidate"]])
    (args.output / "summary.json").write_text(json.dumps(summary, indent=2) + "\n")


if __name__ == "__main__":
    main()
