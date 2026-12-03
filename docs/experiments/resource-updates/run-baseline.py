"""Collect one-revision production update baselines, one leaf per process."""
import argparse
import json
import os
from pathlib import Path
import subprocess


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("binary", type=Path)
    parser.add_argument("--size", type=int, default=38098)
    parser.add_argument("--iterations", type=int, default=20)
    parser.add_argument("--probe", action="store_true")
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    args.output.mkdir(parents=True, exist_ok=True)
    env = dict(os.environ, GOMAXPROCS="4", RULEIX_RESOURCE_SIZE=str(args.size))
    if args.probe:
        env["RULEIX_RESOURCE_REQUIRE_PROBE"] = "1"
    results = {}
    for batch in (1, 16, 256):
        for operation in ("changed", "unchanged", "delete-cycle"):
            for load in ("isolated", "readers"):
                case = f"{args.size}/{batch}/{operation}/{load}"
                pattern = "^BenchmarkResourceProductionContention$/" + "/".join(
                    "^" + part + "$" for part in case.split("/"))
                text = subprocess.check_output(
                    [str(args.binary.resolve()), "-test.run=^TestResourceCensus",
                     "-test.bench=" + pattern, f"-test.benchtime={args.iterations}x",
                     "-test.benchmem"], env=env, text=True)
                (args.output / (case.replace("/", "-") + ".txt")).write_text(text)
                for line in text.splitlines():
                    if line.startswith("BenchmarkResourceProductionContention/"):
                        words = line.split()
                        results[case] = {words[i + 1]: float(words[i])
                                         for i in range(2, len(words) - 1, 2)}
                if case not in results:
                    raise RuntimeError("Selected benchmark did not execute: " + case)
                if args.probe and "write-hold-p50-us" not in results[case]:
                    raise RuntimeError("Missing direct publication timing: " + case)
                (args.output / "samples.json").write_text(json.dumps(results, indent=2) + "\n")
                print(case, flush=True)


if __name__ == "__main__":
    main()
