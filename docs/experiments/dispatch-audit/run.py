#!/usr/bin/env python3
"""Prepare controlled routing ablations and reuse the strict public protocol."""

import argparse
import difflib
import importlib.util
import json
import shutil
from pathlib import Path
import subprocess
import sys

import variants

control = argparse.ArgumentParser(add_help=False)
control.add_argument("--variant", choices=variants.NAMES)
control.add_argument("--reuse-baseline", type=Path)
options, remaining = control.parse_known_args()
sys.argv = [sys.argv[0], *remaining]
source = Path(__file__).resolve().parents[1] / "public-production" / "run.py"
spec = importlib.util.spec_from_file_location("public_runner", source)
runner = importlib.util.module_from_spec(spec)
spec.loader.exec_module(runner)
runner.FIXTURES += ["dispatch_audit_test.go"]
original_run, original_prepare, original_measure = runner.run, runner.prepare, runner.measure


def run_with_ablation(command, target, env):
    if command[:2] == ["go", "-C"] and "-c" in command and Path(command[2]).name == "baseline-src" and options.reuse_baseline:
        cached = options.reuse_baseline.resolve()
        current = Path(command[2])
        names = {path.name for path in current.iterdir() if path.is_file()}
        if names != {path.name for path in (cached / "baseline-src").iterdir() if path.is_file()}:
            raise RuntimeError("Reusable baseline has different source files")
        if any((current / name).read_bytes() != (cached / "baseline-src" / name).read_bytes() for name in names):
            raise RuntimeError("Reusable baseline source or fixtures changed")
        metadata = json.loads((cached / "prepared.json").read_text())
        binary = cached / "baseline.test"
        if runner.digest(binary) != metadata["baseline"]["binary_sha256"]:
            raise RuntimeError("Reusable baseline binary changed")
        destination = Path(command[command.index("-o") + 1])
        shutil.copyfile(binary, destination)
        destination.chmod(binary.stat().st_mode & 0o777)
        target.write_text("Reused immutable baseline after byte-identical production, module and fixture checks.\n")
        return {"operation": "reuse", "command": ["copyfile", str(binary), str(destination)],
                "original_build": metadata["baseline"]["build"], "source_identity_verified": True}
    if command[:2] == ["go", "-C"] and "-c" in command and Path(command[2]).name == "candidate-src":
        changed = variants.apply(Path(command[2]), options.variant)
        subprocess.run(["gofmt", "-w", *[str(Path(command[2]) / name) for name in changed]], check=True)
    if "-test.run=^TestProduction" in command:
        command = ["-test.run=^Test(Production|DispatchAudit)" if part == "-test.run=^TestProduction" else part
                   for part in command]
        label = "baseline" if target.name.startswith("baseline") else "candidate"
        env = dict(env, RULEIX_DISPATCH_AUDIT_OUTPUT=str(target.parent / (label + "-route-facts.json")),
                   RULEIX_DISPATCH_AUDIT_STRATEGY="Local" if label == "candidate" and options.variant == "local" else "Typed")
    return original_run(command, target, env)


def prepare_ablation(args, env):
    if runner.git("rev-parse", args.baseline).strip() != runner.git("rev-parse", args.candidate).strip():
        raise RuntimeError("Both audit builds must use the same production revision")
    if not options.variant or not args.harness:
        raise RuntimeError("Pin --variant and --harness")
    original_prepare(args, env)
    path = args.output / "prepared.json"
    metadata = json.loads(path.read_text())
    before, after = metadata["baseline"]["production_sha256"], metadata["candidate"]["production_sha256"]
    differences = sorted(name for name in set(before) | set(after) if before.get(name) != after.get(name))
    if not differences:
        raise RuntimeError("No production difference was introduced")
    patches = []
    for name in differences:
        old = (args.output / "baseline-src" / name).read_text()
        new = (args.output / "candidate-src" / name).read_text()
        patches.extend(difflib.unified_diff(old.splitlines(True), new.splitlines(True),
                                           fromfile="Default/" + name, tofile=options.variant + "/" + name))
    (args.output / "ablation.patch").write_text("".join(patches))
    metadata["audit"] = {"baseline": "Default Typed", "candidate": options.variant,
                         "changed_files": differences, "only_temporary_sources_changed": True,
                         "timed_entry": "Public Index.Search; one context per complete request",
                         "unit_policy": "Scalar oracle covers synthetic cases and original production inputs."}
    runner.write_json(path, metadata)


def measure_ablation(args, env):
    metadata = json.loads((args.output / "prepared.json").read_text())
    if metadata["audit"]["candidate"] != options.variant:
        raise RuntimeError("Selected variant differs from the immutable prepared pair")
    return original_measure(args, env)


runner.run, runner.prepare, runner.measure = run_with_ablation, prepare_ablation, measure_ablation
if "measure" in sys.argv:
    if not any(x == "--iterations" or x.startswith("--iterations=") for x in sys.argv):
        sys.argv += ["--iterations", "20000"]
    if not any(x == "--cycles" or x.startswith("--cycles=") for x in sys.argv):
        sys.argv += ["--cycles", "2"]
runner.main()
