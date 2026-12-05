"""Rebuild the direct-native experiment without modifying the checkout.

Usage: reproduce.py /tmp/native-reproduction [--sources-only | --measure]
Measurements include five-million-row controls and need several minutes and RAM.
"""
import argparse
import base64
import gzip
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
parser.add_argument("--sources-only", action="store_true")
parser.add_argument("--measure", action="store_true")
parser.add_argument("--checkpoint", choices=["accepted", "published", "verified", "posting-view"], default="posting-view")
args = parser.parse_args()
fixtures = Path(__file__).resolve().parent
repo = fixtures.parents[2]
out = args.output.resolve()
out.mkdir(parents=True, exist_ok=False)
env = {**os.environ, "GOMAXPROCS": "1"}
meta = json.loads((fixtures / ("records/" + args.checkpoint + "-metadata.json")).read_text())
archive = subprocess.check_output(["git", "archive", meta["baseline"]], cwd=repo)


def run(command, cwd, name):
    with (out / name).open("w") as stream:
        subprocess.run(command, cwd=cwd, env=env, stdout=stream,
                       stderr=subprocess.STDOUT, check=True)


sources = {}
for variant in ["baseline", "accepted"]:
    source = out / variant
    source.mkdir()
    with tarfile.open(fileobj=io.BytesIO(archive)) as bundle:
        bundle.extractall(source, filter="data")
    if variant == "accepted":
        patch = out / "accepted.patch"
        patch.write_bytes(gzip.decompress(base64.b64decode(
            (fixtures / ("sources/" + args.checkpoint + ".patch.gz.b64")).read_bytes())))
        run(["git", "apply", str(patch)], source, "accepted-apply.txt")
        actual = {p.name: hashlib.sha256(p.read_bytes()).hexdigest()
                  for p in source.glob("*.go") if not p.name.endswith("_test.go")}
        assert actual == meta["production_sha256"]
    else:
        for path in (fixtures / "sources").glob("*_benchmark_test.go.txt"):
            (source / path.name.removesuffix(".txt")).write_bytes(path.read_bytes())
        if args.checkpoint != "accepted":
            for path in (fixtures / "sources/published-overlays").glob("*_benchmark_test.go.txt"):
                (source / path.name.removesuffix(".txt")).write_bytes(path.read_bytes())
    sources[variant] = source
    if not args.sources_only:
        run(["go", "test", "-c", "-o", str(out / (variant + ".test")), "."],
            source, variant + "-build.txt")
if args.sources_only:
    print("Reconstructed release-based baseline and verified accepted production hashes:", out)
    raise SystemExit(0)

for variant, source in sources.items():
    work = out / ("oracle-" + variant + "-source")
    work.mkdir()
    (work / "main.go").write_bytes((fixtures / "sources/oracle.go.txt").read_bytes())
    (work / "go.mod").write_text("module nativereproduction\n\ngo 1.27\n\n"
                               "require github.com/typomaker/ruleix v0.0.0\n"
                               "replace github.com/typomaker/ruleix => " + str(source) + "\n")
    run(["go", "build", "-mod=mod", "-o", str(out / ("oracle-" + variant)), "."],
        work, "oracle-" + variant + "-build.txt")
    run([str(out / ("oracle-" + variant))], work, "oracle-" + variant + ".txt")
assert (out / "oracle-baseline.txt").read_bytes() == (out / "oracle-accepted.txt").read_bytes()
for name in ["measure-accepted.py", "measure-published.py", "measure-final.py", "measure-final-hit.py", "measure-view.py", "measure-view-hit.py", "summarize-matrix.py"]:
    shutil.copyfile(fixtures / name, out / name)
if args.measure:
    if args.checkpoint != "accepted":
        alias = {"verified": "final", "posting-view": "view"}.get(args.checkpoint, "published")
        shutil.copyfile(out / "accepted.test", out / (alias + ".test"))
        shutil.copyfile(out / "baseline.test", out / "baseline-followup.test")
        filename = args.checkpoint + "-metadata.json"
        shutil.copyfile(fixtures / "records" / filename, out / filename)
    script = {"accepted": "measure-accepted.py", "published": "measure-published.py",
              "verified": "measure-final.py", "posting-view": "measure-view.py"}[args.checkpoint]
    if args.checkpoint in ["verified", "posting-view"]:
        hit = "measure-view-hit.py" if args.checkpoint == "posting-view" else "measure-final-hit.py"
        subprocess.run(["python3", str(out / hit)], cwd=out, env=env, check=True)
    subprocess.run(["python3", str(out / script)], cwd=out, env=env, check=True)
print(out)
