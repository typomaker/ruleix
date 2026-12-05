#!/usr/bin/env python3
"""Sample every allocation without changing prepared production or fixtures."""

import argparse
import fcntl
import importlib.util
import json
import os
from pathlib import Path

PATTERN = ("^BenchmarkNativeConsumers$/^AllRange$/^Slots=32$/^Batch=100$/^Unique=true$|"
           "^BenchmarkNativeConsumers$/^CompareGTE$/^Slots=8$/^Batch=100$/^Unique=true$")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--dump", type=Path, required=True)
    args = parser.parse_args()
    source = Path(__file__).resolve().parents[1] / "public-production" / "run.py"
    spec = importlib.util.spec_from_file_location("public_runner", source)
    runner = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(runner)
    root = args.output.resolve()
    prepared = json.loads((root / "prepared.json").read_text())
    env = dict(os.environ, GOMAXPROCS="1", GOGC="100", RULEIX_PRODUCTION_DUMP=str(args.dump.resolve()))
    with open("/private/tmp/ruleix-benchmark.lock", "a") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        runner.idle()
        if runner.digest(args.dump.resolve()) != runner.EXPECTED_DUMP:
            raise RuntimeError("Dump differs from the original production snapshot")
        output = root / "range-exact-memory"
        output.mkdir()
        records = []
        for variant in ["baseline", "candidate"]:
            binary = root / (variant + ".test")
            if runner.digest(binary) != prepared[variant]["binary_sha256"]:
                raise RuntimeError("Prepared binary changed")
            records.append(runner.run([
                str(binary), "-test.run=^$", "-test.bench=" + PATTERN,
                "-test.benchtime=32x", "-test.cpu=1", "-test.benchmem", "-test.memprofilerate=1",
                "-test.memprofile=" + str(output / (variant + ".mem")),
            ], output / (variant + "-profile.txt"), env))
            for sample in ["alloc_objects", "alloc_space", "inuse_space"]:
                records.append(runner.run([
                    "go", "tool", "pprof", "-top", "-nodecount=50", "-sample_index=" + sample,
                    str(binary), str(output / (variant + ".mem")),
                ], output / (variant + "-" + sample + "-top.txt"), env))
        runner.write_json(output / "metadata.json", {
            "scope": "Setup and broad native searches; every allocation sampled. Profile timing is excluded.",
            "memory_profile_rate": 1, "iterations": 32, "prepared": prepared,
            "dump_sha256": runner.EXPECTED_DUMP, "runs": records,
        })


if __name__ == "__main__":
    main()
