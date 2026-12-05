#!/usr/bin/env python3
"""Report exploratory rank checks for means and per-run tail latency samples."""

import argparse
import importlib.util
import json
from pathlib import Path
import sys

sys.dont_write_bytecode = True
source = Path(__file__).resolve().parents[1] / "cardinality-work/significance.py"
spec = importlib.util.spec_from_file_location("rank_statistics", source)
statistics = importlib.util.module_from_spec(spec)
spec.loader.exec_module(statistics)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory", type=Path)
    parser.add_argument("--prefix", default="run")
    args = parser.parse_args()
    results = []
    for path in sorted(args.directory.glob(args.prefix + "-summary*.json")):
        for row in json.loads(path.read_text()):
            if row["unit"] not in {"ns/op", "p99-ns/request", "p99.9-ns/request"}:
                continue
            before, after = row["samples"]["baseline"], row["samples"]["candidate"]
            pvalue = statistics.rank_pvalue(before, after)
            state = "insufficient samples"
            if min(len(before), len(after)) >= 6:
                state = "not resolved"
                if pvalue < 0.05 and row["delta_percent"]:
                    state = "slower" if row["delta_percent"] > 0 else "faster"
            result = {"benchmark": row["benchmark"], "unit": row["unit"],
                      "delta_percent": row["delta_percent"], "p_two_sided": pvalue,
                      "state": state, "samples_per_variant": [len(before), len(after)]}
            results.append(result)
            if state == "slower":
                print(json.dumps(result))
    if not results:
        raise SystemExit("No latency summaries found")
    target = args.directory / (args.prefix + "-latency-significance.json")
    target.write_text("[\n" + ",\n".join(json.dumps(row) for row in results) + "\n]\n")
    print(f"Checked {len(results)} latency metrics; exploratory, without multiplicity adjustment.")


if __name__ == "__main__":
    main()
