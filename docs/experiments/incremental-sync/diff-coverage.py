"""Measure changed executable-line coverage from a Go coverprofile."""
import argparse
from collections import defaultdict
from pathlib import Path
import re
import subprocess


def git(*args):
    return subprocess.check_output(["git", *args], text=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("profile", type=Path)
    parser.add_argument("--base", default="HEAD")
    args = parser.parse_args()
    changed = defaultdict(set)
    path = None
    for line in git("diff", args.base, "--unified=0", "--", "*.go").splitlines():
        if line.startswith("+++ b/"):
            path = line[6:]
        elif line.startswith("@@") and path:
            span = re.search(r"\+(\d+)(?:,(\d+))?", line)
            start, count = int(span[1]), int(span[2] or 1)
            changed[path].update(range(start, start + count))
    for path in git("ls-files", "--others", "--exclude-standard").splitlines():
        if path.endswith(".go"):
            changed[path].update(range(1, len(Path(path).read_text().splitlines()) + 1))
    covered = defaultdict(dict)
    for line in args.profile.read_text().splitlines()[1:]:
        location, _, hits = line.rsplit(" ", 2)
        path, span = location.rsplit(":", 1)
        path = path.removeprefix("github.com/typomaker/ruleix/")
        first, last = span.split(",")
        start, end = int(first.split(".")[0]), int(last.split(".")[0])
        for number in range(start, end + 1):
            if number in changed.get(path, set()):
                covered[path][number] = covered[path].get(number, False) or int(hits) > 0
    total = hit = 0
    for path, lines in sorted(covered.items()):
        total += len(lines)
        hit += sum(lines.values())
        missing = [str(number) for number, present in lines.items() if not present]
        if missing:
            print(f"{path}: uncovered changed lines: {','.join(missing)}")
    if not total:
        raise SystemExit("No changed executable lines found for this base and profile")
    print(f"TOTAL {hit}/{total}: {hit / total:.2%}")
    if hit / total < 0.9:
        raise SystemExit(1)


if __name__ == "__main__":
    main()
