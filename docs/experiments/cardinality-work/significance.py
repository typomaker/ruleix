#!/usr/bin/env python3
"""Report exact two-sided rank permutation checks for paired benchmark files."""

import argparse
import itertools
import json
from pathlib import Path


def rank_pvalue(before, after):
    values = before + after
    ranks = [1 + sum(value < item for value in values)
             + (sum(value == item for value in values) - 1) / 2 for item in values]
    center = len(before) * (len(values) + 1) / 2
    observed = abs(sum(ranks[:len(before)]) - center)
    extreme = total = 0
    for selected in itertools.combinations(ranks, len(before)):
        total += 1
        extreme += abs(sum(selected) - center) >= observed - 1e-9
    return extreme / total


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory", type=Path)
    parser.add_argument("suite")
    args = parser.parse_args()
    results = []
    for source in sorted(args.directory.glob(args.suite + "-summary*.json")):
        for row in json.loads(source.read_text()):
            if row["unit"] != "ns/op":
                continue
            before, after = row["samples"]["baseline"], row["samples"]["candidate"]
            pvalue = rank_pvalue(before, after)
            state = "insufficient samples"
            if min(len(before), len(after)) >= 6:
                state = "not resolved"
                if pvalue < 0.05 and row["delta_percent"] != 0:
                    state = "slower" if row["delta_percent"] > 0 else "faster"
            result = {"benchmark": row["benchmark"], "delta_percent": row["delta_percent"],
                      "p_two_sided": pvalue, "state": state,
                      "samples_per_variant": [len(before), len(after)]}
            results.append(result)
            if state == "slower":
                print(json.dumps(result))
    target = args.directory / (args.suite + "-significance.json")
    target.write_text("[\n" + ",\n".join(json.dumps(row) for row in results) + "\n]\n")
    print(f"Checked {len(results)} cases; at least six samples are required for a resolved label.")


if __name__ == "__main__":
    main()
