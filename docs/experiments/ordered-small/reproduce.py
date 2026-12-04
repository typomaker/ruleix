"""Rebuild frozen compact-posting experiments without touching the worktree.

Usage: python3 docs/experiments/ordered-small/reproduce.py /tmp/ordered-repro
Add --measure to run all matched series serially after every build completes.
Measurements take several minutes; the five-million-row controls need ample RAM.
"""
import argparse
import base64
import hashlib
import io
import json
import os
from pathlib import Path
import shutil
import subprocess
import tarfile

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("output", type=Path)
parser.add_argument("--measure", action="store_true")
parser.add_argument("--sources-only", action="store_true")
args = parser.parse_args()
fixtures = Path(__file__).resolve().parent
repo = fixtures.parents[2]
out = args.output.resolve()
out.mkdir(parents=True, exist_ok=False)
env = {**os.environ, "GOMAXPROCS": "1"}
metadata = json.loads((fixtures / "records/environment.json").read_text())
metadata["variants"] = {}
revision = metadata["baseline_revision"]
archive = subprocess.check_output(["git", "archive", revision], cwd=repo)


def run(command, cwd, name):
    with (out / name).open("w") as stream:
        subprocess.run(command, cwd=cwd, env=env, stdout=stream,
                       stderr=subprocess.STDOUT, check=True)


def patch_path(name):
    path = out / name
    path.write_bytes(base64.b64decode((fixtures / "sources" / (name + ".b64")).read_bytes()))
    return path


def prepare(variant, heap=False):
    name = variant + ("-heap" if heap else "")
    source = out / name
    source.mkdir()
    with tarfile.open(fileobj=io.BytesIO(archive)) as bundle:
        bundle.extractall(source, filter="data")
    candidate = "bulk" if variant == "cached" else variant
    if variant != "before":
        run(["git", "apply", str(patch_path(candidate + ".patch"))],
            source, name + "-apply.txt")
        for path in (fixtures / "sources").glob(candidate + "-*.go.txt"):
            (source / path.name.removeprefix(candidate + "-").removesuffix(".txt")).write_bytes(path.read_bytes())
        if variant == "cached":
            run(["git", "apply", str(patch_path("cached.patch"))],
                source, name + "-cache-apply.txt")
    # The heap exporter runs outside the timed interval. The measured loops,
    # generators, and queries are the same in both harness generations.
    harness = "bulk" if heap or candidate == "bulk" else "first"
    for suffix in ["ordered_small_benchmark_test.go", "ordered_small_production_benchmark_test.go"]:
        (source / suffix).write_bytes((fixtures / "sources" / (harness + "-" + suffix + ".txt")).read_bytes())
    tests = (fixtures / "sources/first-ordered_small_test.go.txt").read_text()
    if variant == "before":
        tests = "\n".join(line for line in tests.splitlines() if "require.NotNil(t, r.index.small)" not in line) + "\n"
    (source / "ordered_small_test.go").write_text(tests)
    original = json.loads((fixtures / "records" / (variant + "-metadata.json")).read_text())
    hashes = {p.name: hashlib.sha256(p.read_bytes()).hexdigest()
              for p in source.glob("*.go") if not p.name.endswith("_test.go")}
    assert hashes == original["production_sources_sha256"], name
    if not args.sources_only:
        run(["go", "test", "-c", "-o", str(out / (name + ".test")), "."],
            source, name + "-build.txt")
    metadata["variants"][variant] = {**original, "reproduced_source": str(source)}
    return source


sources = {}
for variant in ["before", "first", "bulk", "cached"]:
    sources[variant] = prepare(variant)
prepare("before", heap=True)
prepare("bulk", heap=True)
(out / "metadata.json").write_text(json.dumps(metadata, indent=2) + "\n")
if args.sources_only:
    print("Verified all six reconstructed production trees:", out)
    raise SystemExit(0)
for variant, source in sources.items():
    work = out / ("oracle-" + variant + "-src")
    work.mkdir()
    (work / "main.go").write_bytes((fixtures / "sources/oracle.go.txt").read_bytes())
    (work / "go.mod").write_text("module orderedoracle\n\ngo 1.27\n\n"
                               "require github.com/typomaker/ruleix v0.0.0\n"
                               "replace github.com/typomaker/ruleix => " + str(source) + "\n")
    run(["go", "build", "-mod=mod", "-o", str(out / ("oracle-" + variant)), "."],
        work, "oracle-" + variant + "-build.txt")
    run([str(out / ("oracle-" + variant))], work, "oracle-" + variant + ".txt")
digests = [json.loads((out / ("oracle-" + v + ".txt")).read_text()) for v in sources]
assert all(value == digests[0] for value in digests)
for name in ["measure.py", "measure-bulk.py", "measure-cached.py", "summarize.py"]:
    shutil.copyfile(fixtures / name, out / name)
if args.measure:
    for name in ["measure.py", "measure-bulk.py", "measure-cached.py", "summarize.py"]:
        subprocess.run(["python3", str(out / name)], cwd=out, env=env, check=True)
print(out)
