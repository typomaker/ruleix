#!/usr/bin/env python3
"""Archive bounded measurement evidence, excluding binaries, dumps and source trees."""

import argparse
import gzip
import hashlib
import json
from pathlib import Path
import shutil
import subprocess

PAIRS = ["refresh-v2", "cache", "clear", "clear-parent", "immutable-parent", "prefix-parent",
         "minimum-parent", "lazy-parent", "adaptive-parent", "filter-parent", "filter-original",
         "ranked-flags-parent", "ranked-flags-original", "captured-parent", "ordering-final", "final",
         "prefix-model-v3", "dispatch-parent", "final-dispatch", "shadow-parent", "direct-parent",
         "release", "native-key-parent", "release-final"]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("source", type=Path)
    parser.add_argument("destination", type=Path)
    args = parser.parse_args()
    args.destination.mkdir(parents=True, exist_ok=True)
    copied = []
    for name in PAIRS:
        base = args.source / name
        if not base.exists():
            continue
        paths = subprocess.check_output(["rg", "--files", "--hidden", "--no-ignore", str(base)], text=True)
        for row in paths.splitlines():
            source = Path(row)
            relative = source.relative_to(base)
            if relative.parts[0] in {"source", "baseline-src", "candidate-src"}:
                continue
            if source.suffix not in {".txt", ".json", ".cpu", ".mem"}:
                continue
            target = args.destination / name / relative
            target.parent.mkdir(parents=True, exist_ok=True)
            if source.suffix in {".cpu", ".mem"}:
                shutil.copyfile(source, target)
            else:
                content = source.read_text().expandtabs(4)
                content = "\n".join(line.rstrip() for line in content.splitlines()) + "\n"
                if source.suffix == ".json" and len(content.splitlines()) > 480:
                    content = json.dumps(json.loads(content)) + "\n"
                if len(content.splitlines()) > 500:
                    raise RuntimeError("Unbounded text evidence: " + str(source))
                target.write_text(content)
            copied.append({"path": str(target.relative_to(args.destination)),
                           "source_sha256": hashlib.sha256(source.read_bytes()).hexdigest(),
                           "archive_sha256": hashlib.sha256(target.read_bytes()).hexdigest()})
    for name in ["captured.cover", "final.cover"]:
        source = args.source / name
        if source.exists():
            target = args.destination / "verification" / (name + ".gz")
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_bytes(gzip.compress(source.read_bytes(), mtime=0))
    (args.destination / "archive.json").write_text(json.dumps({
        "normalization": "Tabs expanded, trailing whitespace removed, long JSON compacted; numeric samples unchanged.",
        "excluded": "Production dump, executable binaries, full source archives and unrelated staged work.",
        "files": copied,
    }) + "\n")
    print("Archived", len(copied), "measurement files")


if __name__ == "__main__":
    main()
