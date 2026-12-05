#!/usr/bin/env python3
"""Archive bounded route evidence without binaries, source trees or input rows."""

import argparse
import hashlib
import json
from pathlib import Path
import shutil


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("source", type=Path)
    parser.add_argument("destination", type=Path)
    args = parser.parse_args()
    args.destination.mkdir(parents=True, exist_ok=True)
    records = []
    for source in sorted((args.source / "pair").rglob("*")):
        if not source.is_file():
            continue
        relative = source.relative_to(args.source / "pair")
        if relative.parts[0] in {"baseline-src", "candidate-src"}:
            continue
        if source.suffix not in {".txt", ".json", ".patch", ".cpu", ".mem"}:
            continue
        target = args.destination / relative
        target.parent.mkdir(parents=True, exist_ok=True)
        if source.suffix in {".cpu", ".mem"}:
            shutil.copyfile(source, target)
        else:
            text = "\n".join(line.rstrip() for line in source.read_text().expandtabs(4).splitlines()) + "\n"
            if source.suffix == ".json" and len(text.splitlines()) > 480:
                text = json.dumps(json.loads(text)) + "\n"
            if len(text.splitlines()) > 500:
                raise RuntimeError("Unbounded evidence: " + str(source))
            target.write_text(text)
        records.append({"path": str(relative), "source_sha256": hashlib.sha256(source.read_bytes()).hexdigest(),
                        "archive_sha256": hashlib.sha256(target.read_bytes()).hexdigest()})
    checks = args.destination / "verification"
    checks.mkdir(exist_ok=True)
    for name in ["dispatch.json", "diagnostics-test.txt", "tests.txt", "vet.txt", "lint.txt", "plan.json"]:
        source = args.source / name
        target = checks / name
        text = source.read_text().expandtabs(4)
        target.write_text("\n".join(line.rstrip() for line in text.splitlines()) + "\n")
    (args.destination / "archive.json").write_text(json.dumps({
        "normalization": "Tabs expanded, trailing whitespace removed, long JSON compacted; numeric samples unchanged.",
        "excluded": "Raw production input, executable binaries, source trees and unrelated staged changes.",
        "files": records,
    }) + "\n")
    print("Archived", len(records), "route measurement files")


if __name__ == "__main__":
    main()
