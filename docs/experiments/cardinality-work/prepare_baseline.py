#!/usr/bin/env python3
"""Prepare baseline production sources with the recorded benchmark harness."""

import argparse
import io
from pathlib import Path
import subprocess
import tarfile


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("destination", type=Path)
    args = parser.parse_args()
    if args.destination.exists():
        raise SystemExit("Refusing to overwrite an existing destination")
    archive = subprocess.check_output(["git", "archive", "8f71207"])
    args.destination.mkdir(parents=True)
    with tarfile.open(fileobj=io.BytesIO(archive)) as source:
        source.extractall(args.destination, filter="data")
    harness = subprocess.check_output(["git", "show", "c9a7fdc:cardinality_work_test.go"], text=True)
    # These test-only wrappers were added with the boundary correction. The
    # earlier baseline build used the same tests without the new capability.
    harness = harness.replace("children[i] = &auditBoundaryCostlyRule{costlyEstimateRule: probes[i]}",
                              "children[i] = probes[i]")
    harness = harness.replace("[]Rule[int]{first, &auditBoundaryCostlyRule{costlyEstimateRule: later}}",
                              "[]Rule[int]{first, later}")
    if "auditBoundaryCostlyRule" in harness:
        raise SystemExit("Unexpected baseline harness dependency")
    (args.destination / "cardinality_work_test.go").write_text(harness)
    print(args.destination)


if __name__ == "__main__":
    main()
