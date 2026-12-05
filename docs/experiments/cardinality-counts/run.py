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
runner.main()
