#!/usr/bin/env python3
"""Build a common public-API harness, then compare identical production streams."""

import argparse
import fcntl
import hashlib
import io
import json
import os
from pathlib import Path
import platform
import re
import subprocess
import tarfile
import time

REPO = Path(__file__).resolve().parents[3]
FIXTURES = [
    "production_dump_schema_test.go", "production_dump_workload_test.go",
    "production_batch_test.go", "production_batch_cohort_test.go",
    "production_batch_stream_test.go", "production_batch_stream_checks_test.go",
    "production_public_oracle_test.go", "production_public_digest_test.go",
    "production_dump_local_differential_test.go", "production_public_benchmark_test.go",
]
ORDER = ["baseline", "candidate", "candidate", "baseline", "baseline", "candidate"]
EXPECTED_DUMP = "ad126179e389201fdacc5b2ab5ff202e76506340ee2d9b3f5207a96d14ec9472"


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def git(*args):
    return subprocess.check_output(["git", *args], cwd=REPO)


def idle():
    lines = subprocess.check_output(["ps", "-axo", "pid=,comm="], text=True)
    busy = []
    for line in lines.splitlines():
        fields = line.split(None, 1)
        if len(fields) != 2:
            continue
        name = Path(fields[1]).name
        if name in {"go", "compile", "link", "asm", "clang", "rustc", "cargo", "docker-buildx"} or name.endswith(".test"):
            busy.append(line.strip())
    if busy:
        raise RuntimeError("Wait for other builds/tests: " + "; ".join(busy))


def run(command, target, env):
    if target.exists():
        raise RuntimeError("Refusing to overwrite " + str(target))
    idle()
    started = time.time()
    load_start = os.getloadavg()
    with target.open("w") as stream:
        subprocess.run(command, cwd=REPO, env=env, stdout=stream, stderr=subprocess.STDOUT, check=True)
    idle()
    if any(arg.startswith("-test.bench=") for arg in command):
        matched = re.search(r"^Benchmark\S+\s+\d+\s+[\d.]+\s+ns/op", target.read_text(), re.MULTILINE)
        if matched is None:
            raise RuntimeError("No benchmark samples were produced: " + str(target))
    return {"command": command, "output": target.name, "started": started,
            "seconds": time.time() - started, "loadavg_start": load_start,
            "loadavg_end": os.getloadavg()}


def write_json(path, value):
    text = json.dumps(value, indent=2)
    if len(text.splitlines()) > 480:
        text = json.dumps(value)
    path.write_text(text + "\n")


def prepare(args, env):
    target = args.output / "prepared.json"
    if target.exists():
        raise RuntimeError("Choose a new task directory; prepared source must stay immutable")
    harness = git("rev-parse", args.harness).decode().strip() if args.harness else None
    fixture_data = {name: git("show", harness + ":" + name) if harness else (REPO / name).read_bytes()
                    for name in FIXTURES}
    metadata = {"go": subprocess.check_output(["go", "version"], text=True).strip(),
                "platform": platform.platform(), "GOMAXPROCS": 1, "GOGC": 100,
                "harness_revision": harness or "working tree",
                "fixture_sha256": {name: hashlib.sha256(data).hexdigest() for name, data in fixture_data.items()}}
    for variant, revision in [("baseline", args.baseline), ("candidate", args.candidate)]:
        resolved = git("rev-parse", revision).decode().strip()
        names = git("ls-tree", "--name-only", resolved).decode().splitlines()
        production = [name for name in names if name.endswith(".go") and not name.endswith("_test.go")]
        archive = git("archive", resolved, *production, "go.mod", "go.sum")
        source = args.output / (variant + "-src")
        source.mkdir()
        with tarfile.open(fileobj=io.BytesIO(archive)) as bundle:
            bundle.extractall(source, filter="data")
        for name in FIXTURES:
            (source / name).write_bytes(fixture_data[name])
        (source / "heap_probe_test.go").write_text(
            'package ruleix_test\nimport "runtime"\n'
            'func heapAlloc() uint64 { var m runtime.MemStats; runtime.ReadMemStats(&m); return m.HeapAlloc }\n')
        binary = args.output / (variant + ".test")
        build = run(["go", "-C", str(source), "test", "-c", "-o", str(binary)],
                    args.output / (variant + "-build.txt"), env)
        metadata[variant] = {"revision": resolved, "binary_sha256": digest(binary), "build": build,
                             "production_sha256": {name: digest(source / name) for name in production}}
    write_json(target, metadata)


def measure(args, env):
    metadata = json.loads((args.output / "prepared.json").read_text())
    dump = args.dump.resolve()
    actual = digest(dump)
    if actual != EXPECTED_DUMP:
        raise RuntimeError("Dump differs from the original 96,630-row snapshot; review the new fixture explicitly")
    env = dict(env, RULEIX_PRODUCTION_DUMP=str(dump))
    for variant in ["baseline", "candidate"]:
        binary = args.output / (variant + ".test")
        if digest(binary) != metadata[variant]["binary_sha256"]:
            raise RuntimeError("Prepared binary changed")
    evidence = args.output / (args.label or args.suite)
    evidence.mkdir()
    records = {"dump_sha256": actual, "suite": args.suite, "iterations": args.iterations, "cycles": args.cycles,
               "prepared": metadata, "runs": []}
    for variant in ["baseline", "candidate"]:
        variant_env = dict(env, RULEIX_PUBLIC_DIGEST=str(evidence / (variant + "-digest.json")))
        records[variant + "_verification"] = run(
            [str(args.output / (variant + ".test")), "-test.run=^TestProduction", "-test.v"],
            evidence / (variant + "-verification.txt"), variant_env)
    if (evidence / "baseline-digest.json").read_bytes() != (evidence / "candidate-digest.json").read_bytes():
        raise RuntimeError("Oracle/workload/result digests differ")
    pattern = "^BenchmarkProductionBatch$/^(Fresh|Repeated)$/^(mixed|tiny|medium|broad|zero|storezero|slotzero|intersectzero)$/^100$"
    if args.suite in {"long", "profile"}:
        pattern = "^BenchmarkProductionBatch$/^Fresh$/^mixed$/^100$"
    elif args.suite == "short":
        pattern = "^BenchmarkProductionBatch$/^Repeated$/^(mixed|zero|intersectzero|unrelated)$/^(0|1|5|15|100)$"
    if args.pattern:
        pattern = args.pattern
    records["pattern"] = pattern
    order = ORDER * args.cycles if args.suite != "profile" else ["baseline", "candidate"]
    for i, variant in enumerate(order):
        command = [str(args.output / (variant + ".test")), "-test.run=^$",
                   "-test.bench=" + pattern, "-test.benchtime=" + str(args.iterations) + "x",
                   "-test.cpu=1", "-test.benchmem"]
        if args.suite == "profile":
            command += ["-test.cpuprofile=" + str(evidence / (variant + ".cpu")),
                        "-test.memprofile=" + str(evidence / (variant + ".mem"))]
        print(args.suite, i, variant, flush=True)
        records["runs"].append(run(command, evidence / f"run-{i}-{variant}.txt", env))
        write_json(evidence / "metadata.json", records)
    if args.suite == "profile":
        for variant in order:
            for kind, flags in [("cpu", ["-tagfocus=phase=search"]), ("mem", ["-alloc_objects"])]:
                command = ["go", "tool", "pprof", "-top", "-nodecount=30", *flags,
                           str(args.output / (variant + ".test")), str(evidence / (variant + "." + kind))]
                run(command, evidence / f"{variant}-{kind}-top.txt", env)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("phase", choices=["prepare", "measure"])
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--baseline", default="8f71207")
    parser.add_argument("--candidate", default="fe3e041")
    parser.add_argument("--dump", type=Path)
    parser.add_argument("--harness", help="Pinned Git revision for the common test fixtures")
    parser.add_argument("--pattern", help="Override the Go benchmark pattern for focused reviews")
    parser.add_argument("--label", help="New evidence subdirectory name")
    parser.add_argument("--suite", choices=["matrix", "short", "long", "profile", "review"], default="matrix")
    parser.add_argument("--iterations", type=int)
    parser.add_argument("--cycles", type=int)
    args = parser.parse_args()
    if args.iterations is None:
        args.iterations = 1000000 if args.suite in {"long", "profile"} else (200000 if args.suite == "review" else 40000)
    if args.cycles is None:
        args.cycles = 2 if args.suite in {"long", "review"} else 1
    if args.label and not re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9_-]*", args.label):
        parser.error("label must be a plain directory name")
    if args.suite == "review" and not args.pattern:
        parser.error("review requires an explicit --pattern")
    if args.cycles <= 0:
        parser.error("cycles must be positive")
    if args.iterations <= 0:
        parser.error("iterations must be positive")
    if args.phase == "measure" and args.dump is None:
        parser.error("measure requires --dump; skipped tests are not measurement evidence")
    args.output = args.output.resolve()
    args.output.mkdir(parents=True, exist_ok=True)
    env = dict(os.environ, GOMAXPROCS="1", GOGC="100")
    with open("/private/tmp/ruleix-benchmark.lock", "a") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        if args.phase == "prepare":
            prepare(args, env)
        else:
            measure(args, env)


if __name__ == "__main__":
    main()
