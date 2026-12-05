#!/usr/bin/env python3
"""Intersect added/modified source lines with Go executable coverage ranges."""

import argparse
from pathlib import Path
import re
import subprocess


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--base", required=True)
    parser.add_argument("--profile", type=Path, required=True)
    args = parser.parse_args()
    files = ["ordered.go", "compare_by.go", "all_execution.go",
             "all_empty_ranking.go", "cardinality_boundary.go", "all_costly_ranking.go", "between.go",
             "bitmap_pool.go", "search_batch.go", "index_search.go"]
    coverage = {}
    for row in args.profile.read_text().splitlines()[1:]:
        match = re.match(r".*/([^/]+):(\d+)\.\d+,(\d+)\.\d+ (\d+) (\d+)", row)
        if match and match[1] in files and int(match[4]):
            for line in range(int(match[2]), int(match[3]) + 1):
                key = (match[1], line)
                coverage[key] = coverage.get(key, False) or int(match[5]) > 0
    results = []
    for file in files:
        diff = subprocess.check_output(["git", "diff", "--unified=0", args.base, "--", file], text=True)
        number = 0
        for row in diff.splitlines():
            match = re.match(r"@@ .* \+(\d+)", row)
            if match:
                number = int(match[1])
                continue
            if row.startswith(("+++", "---")):
                continue
            if row.startswith("+"):
                code = row[1:].strip()
                key = (file, number)
                if code and code not in ("{", "}", "} else {") and not code.startswith("//") and key in coverage:
                    results.append((file, number, coverage[key], code))
                number += 1
            elif row.startswith(" "):
                number += 1
    hits = sum(row[2] for row in results)
    percent = 100 * hits / len(results) if results else 100
    print(f"Changed executable lines covered: {hits}/{len(results)} ({percent:.1f}%)")
    for file, line, hit, code in results:
        print(f"{file}:{line} {'covered' if hit else 'UNCOVERED'} {code}")
    if percent < 90:
        raise SystemExit("Changed executable coverage is below 90%")


if __name__ == "__main__":
    main()
