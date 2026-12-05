#!/usr/bin/env python3
"""Summarize paired Go benchmark records without interpreting noise as proof."""

import argparse
import json
from pathlib import Path
import statistics


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory", type=Path)
    parser.add_argument("suite")
    args = parser.parse_args()
    samples = {}
    for path in sorted(args.directory.glob(args.suite + "-*-*.txt")):
        variant = path.stem.rsplit("-", 1)[1]
        if variant not in ("baseline", "candidate"):
            continue
        for line in path.read_text().splitlines():
            fields = line.split()
            if not fields or not fields[0].startswith("Benchmark"):
                continue
            for index in range(2, len(fields) - 1, 2):
                try:
                    number = float(fields[index])
                except ValueError:
                    continue
                key = (fields[0], fields[index + 1])
                samples.setdefault(key, {}).setdefault(variant, []).append(number)
    report = []
    for (name, unit), variants in sorted(samples.items()):
        if set(variants) != {"baseline", "candidate"}:
            continue
        before, after = (statistics.median(variants[v]) for v in ("baseline", "candidate"))
        delta = (after / before - 1) * 100 if before else None
        report.append({"benchmark": name, "unit": unit, "baseline": before,
                       "candidate": after, "delta_percent": delta, "samples": variants})
        if unit == "ns/op":
            print(f"{name}: {before:g} -> {after:g} ns/op ({delta:+.2f}%)")
        elif before != after:
            print(f"{name}: {before:g} -> {after:g} {unit}")
    target = args.directory / (args.suite + "-summary.json")
    target.write_text("[\n" + ",\n".join(json.dumps(row) for row in report) + "\n]\n")


if __name__ == "__main__":
    main()
