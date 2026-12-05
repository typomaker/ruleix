#!/usr/bin/env python3
"""Measure the test-only bitmap prefix allocation model, without private data."""

import argparse
import fcntl
import hashlib
import importlib.util
import io
import json
import os
from pathlib import Path
import platform
import statistics
import subprocess
import tarfile

REPO = Path(__file__).resolve().parents[3]
spec = importlib.util.spec_from_file_location("public_runner", REPO / "docs/experiments/public-production/run.py")
runner = importlib.util.module_from_spec(spec)
spec.loader.exec_module(runner)


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def prepare(args, env):
    target = args.output / "prepared.json"
    if target.exists():
        raise RuntimeError("Prepared model must remain immutable")
    revision = runner.git("rev-parse", args.revision).decode().strip()
    names = runner.git("ls-tree", "--name-only", revision).decode().splitlines()
    files = [n for n in names if n.endswith(".go") and not n.endswith("_test.go")] + ["go.mod", "go.sum"]
    source = args.output / "source"
    source.mkdir()
    with tarfile.open(fileobj=io.BytesIO(runner.git("archive", revision, *files))) as bundle:
        bundle.extractall(source, filter="data")
    fixture_path = "docs/experiments/cardinality-counts/prefix_model.go.txt"
    fixture = runner.git("show", args.fixture + ":" + fixture_path) if args.fixture else (REPO / fixture_path).read_bytes()
    (source / "prefix_model_test.go").write_bytes(fixture)
    binary = args.output / "model.test"
    build = runner.run(["go", "-C", str(source), "test", "-c", "-o", str(binary)],
                       args.output / "build.txt", env)
    runner.write_json(target, {"revision": revision, "fixture_revision": args.fixture,
                              "fixture_sha256": hashlib.sha256(fixture).hexdigest(),
                              "source_sha256": {name: sha(source / name) for name in files},
                              "binary_sha256": sha(binary), "build": build,
                              "go": subprocess.check_output(["go", "version"], text=True).strip(),
                              "platform": platform.platform(), "GOMAXPROCS": 1, "GOGC": 100,
                              "scope": "Test-only bitmap prefix model; no production implementation."})


def measure(args, env):
    prepared = json.loads((args.output / "prepared.json").read_text())
    binary = args.output / "model.test"
    if sha(binary) != prepared["binary_sha256"]:
        raise RuntimeError("Model binary changed")
    evidence = args.output / "evidence"
    evidence.mkdir()
    records = {"prepared": prepared, "runs": [], "summary": []}
    for phase, benchmark, cases, count in [
        ("lookup", "BitmapPrefixModel", {"baseline": "LeafSum", "candidate": "Prefix"}, 1000000),
        ("storage", "BitmapPrefixStorage", {"baseline": "NoMetadata", "candidate": "Prefix"}, 128),
    ]:
        samples = {variant: {} for variant in cases}
        for i, variant in enumerate(runner.ORDER * 2):
            target = evidence / f"{phase}-{i}-{variant}.txt"
            command = [str(binary), "-test.run=^$", f"-test.bench=^Benchmark{benchmark}$/^{cases[variant]}$",
                       f"-test.benchtime={count}x", "-test.cpu=1", "-test.benchmem"]
            print(phase, i, variant, flush=True)
            records["runs"].append(runner.run(command, target, env))
            for row in target.read_text().splitlines():
                if not row.startswith("Benchmark"):
                    continue
                fields = row.split()
                for pos in range(2, len(fields) - 1, 2):
                    samples[variant].setdefault(fields[pos + 1], []).append(float(fields[pos]))
        for unit in samples["baseline"]:
            before, after = samples["baseline"][unit], samples["candidate"][unit]
            records["summary"].append({"phase": phase, "unit": unit,
                                       "baseline": statistics.median(before), "candidate": statistics.median(after),
                                       "samples": {"baseline": before, "candidate": after}})
        for variant in cases:
            base = f"{phase}-{variant}"
            command = [str(binary), "-test.run=^$", f"-test.bench=^Benchmark{benchmark}$/^{cases[variant]}$",
                       "-test.benchtime=" + ("1s" if phase == "lookup" else "128x"), "-test.cpu=1",
                       "-test.benchmem", "-test.memprofilerate=1", "-test.cpuprofile=" + str(evidence / (base + ".cpu")),
                       "-test.memprofile=" + str(evidence / (base + ".mem"))]
            records["runs"].append(runner.run(command, evidence / (base + ".txt"), env))
            for kind, flags in [("cpu", []), ("mem", ["-alloc_space"])]:
                command = ["go", "tool", "pprof", "-top", "-nodecount=30", *flags,
                           str(binary), str(evidence / (base + "." + kind))]
                records["runs"].append(runner.run(command, evidence / (base + "-" + kind + "-top.txt"), env))
        runner.write_json(evidence / "metadata.json", records)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("phase", choices=["prepare", "measure"])
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--revision", default="15952ff")
    parser.add_argument("--fixture", help="Git revision containing the exact model fixture")
    args = parser.parse_args()
    args.output = args.output.resolve()
    args.output.mkdir(parents=True, exist_ok=True)
    env = dict(os.environ, GOMAXPROCS="1", GOGC="100")
    with open("/private/tmp/ruleix-benchmark.lock", "a") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        (prepare if args.phase == "prepare" else measure)(args, env)


if __name__ == "__main__":
    main()
