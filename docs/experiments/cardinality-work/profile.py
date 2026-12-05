#!/usr/bin/env python3
"""Capture comparable focused CPU/allocation profiles from a prebuilt binary."""

import argparse
import fcntl
import json
import os
from pathlib import Path
import subprocess
import sys

sys.dont_write_bytecode = True
from run import assert_idle


CASES = {
    "focused": ("^BenchmarkCardinalityWork$", "500ms"),
    "alias": ("^BenchmarkNativeConsumers$/^AllAlias$/^Slots=1$/^Batch=1$/^Unique=true$", "2s"),
    "late-empty": ("^BenchmarkCardinalityNarrowOrder$/^Candidates=1$/^LaterEmpty=true$", "2s"),
    "between-local": ("^BenchmarkLocalBetweenReuse$/^Repeat$/^Local$", "2s"),
}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", type=Path, required=True)
    parser.add_argument("--variant", required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    args.output.mkdir(parents=True, exist_ok=True)
    env = dict(os.environ, GOMAXPROCS="1")
    records = []
    with open("/private/tmp/ruleix-benchmark.lock", "a") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        for case, (pattern, duration) in CASES.items():
            assert_idle()
            base = args.output / f"{args.variant}-{case}"
            if base.with_suffix(".txt").exists():
                raise RuntimeError("Refusing to overwrite " + str(base))
            command = [str(args.binary.resolve()), "-test.run=^$", "-test.bench=" + pattern,
                       "-test.benchtime=" + duration, "-test.cpu=1",
                       "-test.cpuprofile=" + str(base.with_suffix(".cpu")),
                       "-test.memprofile=" + str(base.with_suffix(".mem"))]
            print(f"Profiling {args.variant} {case}", flush=True)
            with base.with_suffix(".txt").open("w") as stream:
                subprocess.run(command, env=env, stdout=stream, stderr=subprocess.STDOUT, check=True)
            assert_idle()
            for kind, flags in [("cpu", []), ("mem", ["-alloc_objects"])]:
                result = subprocess.check_output(["go", "tool", "pprof", "-top", "-nodecount=30", *flags,
                                                  str(args.binary.resolve()), str(base.with_suffix("." + kind))],
                                                 text=True)
                (args.output / f"{args.variant}-{case}-{kind}-top.txt").write_text(result)
            records.append({"case": case, "command": command, "GOMAXPROCS": 1})
        (args.output / f"{args.variant}-metadata.json").write_text(json.dumps(records, indent=2) + "\n")


if __name__ == "__main__":
    main()
