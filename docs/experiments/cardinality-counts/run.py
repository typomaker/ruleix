#!/usr/bin/env python3
"""Reuse the public production protocol with a shared cardinality diagnostic."""

import importlib.util
from pathlib import Path

source = Path(__file__).resolve().parents[1] / "public-production" / "run.py"
spec = importlib.util.spec_from_file_location("public_runner", source)
runner = importlib.util.module_from_spec(spec)
spec.loader.exec_module(runner)
runner.FIXTURES += ["cardinality_counts_benchmark_test.go", "cardinality_minimum_benchmark_test.go",
                    "native_consumers_benchmark_test.go", "native_context_benchmark_test.go"]
original_measure = runner.measure


def measure_with_full_profiles(args, env):
    original_measure(args, env)
    if args.suite != "profile":
        return
    evidence = args.output / (args.label or args.suite)
    records = []
    for variant in ["baseline", "candidate"]:
        for kind, flags in [("cpu", []), ("mem", ["-alloc_objects"])]:
            command = ["go", "tool", "pprof", "-top", "-nodecount=40", *flags,
                       str(args.output / (variant + ".test")), str(evidence / (variant + "." + kind))]
            records.append(runner.run(command, evidence / f"{variant}-{kind}-full-top.txt", env))
    runner.write_json(evidence / "full-profile-metadata.json", {
        "scope": "Whole profiles include setup; native/private diagnostics have no search phase label.",
        "runs": records,
    })


runner.measure = measure_with_full_profiles
runner.main()
