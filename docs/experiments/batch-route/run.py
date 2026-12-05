#!/usr/bin/env python3
"""Compare public Search routes with one context and identical production inputs."""

import difflib
import importlib.util
import json
import sys
from pathlib import Path

source = Path(__file__).resolve().parents[1] / "public-production" / "run.py"
spec = importlib.util.spec_from_file_location("public_runner", source)
runner = importlib.util.module_from_spec(spec)
spec.loader.exec_module(runner)
original_run = runner.run
original_prepare = runner.prepare


def run_with_route(command, target, env):
    if command[:2] == ["go", "-C"] and "-c" in command:
        directory = Path(command[2])
        entry = directory / "search_batch.go"
        text = entry.read_text()
        needle = "return ix.searchBatch(conditions, found, batchTyped, nil)"
        if text.count(needle) != 1:
            raise RuntimeError("Public Search entry changed; review route isolation")
        if directory.name == "baseline-src":
            entry.write_text(text.replace(needle, needle.replace("batchTyped", "batchLocal")))
        elif directory.name != "candidate-src":
            raise RuntimeError("Unexpected source variant")
    return original_run(command, target, env)


def prepare_routes(args, env):
    baseline = runner.git("rev-parse", args.baseline).strip()
    candidate = runner.git("rev-parse", args.candidate).strip()
    if baseline != candidate:
        raise RuntimeError("Route comparison requires the same production revision")
    if not args.harness:
        raise RuntimeError("Pin the common public harness with --harness")
    original_prepare(args, env)
    path = args.output / "prepared.json"
    metadata = json.loads(path.read_text())
    before = metadata["baseline"]["production_sha256"]
    after = metadata["candidate"]["production_sha256"]
    differences = [name for name in set(before) | set(after) if before.get(name) != after.get(name)]
    if differences != ["search_batch.go"]:
        raise RuntimeError("Unexpected production differences: " + repr(differences))
    local = (args.output / "baseline-src/search_batch.go").read_text()
    typed = (args.output / "candidate-src/search_batch.go").read_text()
    if local.replace("return ix.searchBatch(conditions, found, batchLocal, nil)",
                     "return ix.searchBatch(conditions, found, batchTyped, nil)") != typed:
        raise RuntimeError("Production variants differ beyond the strategy constant")
    patch = "".join(difflib.unified_diff(typed.splitlines(True), local.splitlines(True),
                                       fromfile="Typed/search_batch.go", tofile="Local/search_batch.go"))
    (args.output / "route.patch").write_text(patch)
    metadata["route_comparison"] = {
        "baseline": "Local", "candidate": "Typed", "public_entry": "Index.Search",
        "only_difference": "Public Search strategy constant; one context per complete batch on both routes.",
        "timed_bridges": False, "working_tree_production_modified": False,
        "iteration_policy": "User reduced the million-call target: start at 20000 x6 per route; focused repeats only.",
    }
    runner.write_json(path, metadata)


runner.run = run_with_route
runner.prepare = prepare_routes
if "measure" in sys.argv:
    if not any(x == "--iterations" or x.startswith("--iterations=") for x in sys.argv):
        sys.argv += ["--iterations", "20000"]
    if not any(x == "--cycles" or x.startswith("--cycles=") for x in sys.argv):
        sys.argv += ["--cycles", "2"]
runner.main()
