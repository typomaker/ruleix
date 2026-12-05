#!/usr/bin/env python3
"""Run paired prebuilt binaries sequentially under a cooperative machine lock."""

import argparse
import fcntl
import json
import os
from pathlib import Path
import platform
import subprocess
import time


SUITES = {
    "focused": ("^BenchmarkCardinalityWork$", "500ms"),
    "ordering": ("^BenchmarkCardinalityNarrowOrder$", "500ms"),
    "ordering-review": ("^BenchmarkCardinalityNarrowOrder$/^Candidates=(8|16)$/^LaterEmpty=true$", "1s"),
    "between-review": ("^BenchmarkLocalBetweenReuse$/(Repeat|Cycle3)$/(Index|Local)$", "1s"),
    "production-review": ("^BenchmarkProductionShape(LossySearch|Search)$", "1s"),
    "flat-review": ("^BenchmarkAll$/^Flat$", "1s"),
    "exclusion-review": ("^BenchmarkAllWithExclusions$/^Candidates10$/^Local$", "1s"),
    "native-small-review": ("^BenchmarkNativeConsumers$/(EQ|AllAlias)$/Slots=1$/Batch=1$/Unique=true$", "1s"),
    "native-wide-review": ("^BenchmarkNativeConsumers$/AllNative$/Slots=32$/Batch=1$/Unique=(false|true)$", "1s"),
    "native-range-review": ("^BenchmarkNativeConsumers$/^(RangeWildcard|CompareGTE)$/^Slots=8$/^Batch=1$/^Unique=true$", "1s"),
    "native-range-batch-review": ("^BenchmarkNativeConsumers$/^(Range|CompareGTE)$/^Slots=1$/^Batch=100$/^Unique=true$", "1s"),
    "native-skew-review": ("^BenchmarkNativeConsumers$/^SkewedWildcard$/^Slots=8$/^Batch=1$/^Unique=true$", "1s"),
    "native-large-range-review": ("^BenchmarkNativeConsumers$/^(Range|RangeWildcard)$/^Slots=32$/^Batch=1$/^Unique=true$", "1s"),
    "exact-cache-review": ("^BenchmarkProductionShapeExactCacheEntryHit$", "1s"),
    "controls": (
        "^Benchmark(All|LocalAllCardinalityReuse|AllCardinalityOrder|"
        "AllSkewedEquality|AllWithExclusions|Ordered|LocalOrderedReuse|"
        "LocalCompareByReuse|LocalBetweenReuse|ProductionShapeSearch|"
        "ProductionShapeLossySearch|ProductionShapeExactCacheEntryHit)$",
        "200ms",
    ),
    "native": ("^BenchmarkNativeConsumers$", "100ms"),
    "native-allocation-review": ("^BenchmarkNativeConsumers$/(AllRange|CompareGTE)$/Slots=(8|32)$/Batch=100$/Unique=true$", "64x"),
    "wildcard-allocation-review": ("^BenchmarkNativeConsumers$/^RangeWildcard$/^Slots=(8|32)$/^Batch=100$/^Unique=true$", "64x"),
    "memory": ("^BenchmarkProductionShapeLocalRetainedMemory$", "64x"),
    "index-memory": ("^BenchmarkProductionShapeRetainedMemory$", "8x"),
}


def assert_idle():
    processes = subprocess.check_output(["ps", "-axo", "pid=,comm="], text=True)
    busy = []
    for row in processes.splitlines():
        fields = row.strip().split(maxsplit=1)
        if len(fields) != 2:
            continue
        name = Path(fields[1]).name
        if name in {"go", "compile", "link", "asm", "clang", "rustc", "cargo", "docker-buildx"} or name.endswith(".test"):
            busy.append(row.strip())
    if busy:
        raise RuntimeError("Another build/test is active: " + "; ".join(busy))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--baseline", required=True, type=Path)
    parser.add_argument("--candidate", required=True, type=Path)
    parser.add_argument("--output", required=True, type=Path)
    parser.add_argument("--suite", required=True, choices=SUITES)
    parser.add_argument("--cycles", type=int, default=1)
    args = parser.parse_args()
    args.output.mkdir(parents=True, exist_ok=True)
    pattern, duration = SUITES[args.suite]
    binaries = {"baseline": args.baseline.resolve(), "candidate": args.candidate.resolve()}
    env = dict(os.environ, GOMAXPROCS="1")
    if args.suite.endswith("allocation-review"):
        env["GOGC"] = "off"
    with open("/private/tmp/ruleix-benchmark.lock", "a") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        assert_idle()
        metadata = {
            "baseline": str(binaries["baseline"]),
            "candidate": str(binaries["candidate"]),
            "platform": platform.platform(),
            "go": subprocess.check_output(["go", "version"], text=True).strip(),
            "head": subprocess.check_output(["git", "rev-parse", "HEAD"], text=True).strip(),
            "suite": args.suite,
            "GOMAXPROCS": 1,
            "GOGC": env.get("GOGC", "default"),
            "runs": [],
        }
        order = ["baseline", "candidate", "candidate", "baseline", "baseline", "candidate"] * args.cycles
        for index, variant in enumerate(order):
            assert_idle()
            command = [str(binaries[variant]), "-test.run=^$", "-test.bench=" + pattern,
                       "-test.benchtime=" + duration, "-test.cpu=1", "-test.count=1"]
            target = args.output / f"{args.suite}-{index}-{variant}.txt"
            if target.exists():
                raise RuntimeError("Refusing to overwrite " + str(target))
            started = time.time()
            load_start = os.getloadavg()
            print(f"Starting {args.suite} {index} {variant}", flush=True)
            with target.open("w") as stream:
                subprocess.run(command, env=env, stdout=stream, stderr=subprocess.STDOUT, check=True)
            assert_idle()
            metadata["runs"].append({"variant": variant, "command": command,
                                      "started": started, "seconds": time.time() - started,
                                      "loadavg_start": load_start, "loadavg_end": os.getloadavg(),
                                      "output": target.name})
            (args.output / (args.suite + "-metadata.json")).write_text(json.dumps(metadata, indent=2) + "\n")
        print("Finished " + args.suite, flush=True)


if __name__ == "__main__":
    main()
