"""Check repository text, local Markdown destinations and the runnable README."""

import os
from pathlib import Path
import re
import subprocess
import tempfile
from urllib.parse import unquote, urlsplit


def markdown(text):
    """Ignore code blocks and inline code, preserving lines for diagnostics."""
    fence = None
    for number, line in enumerate(text.splitlines(), 1):
        marker = re.match(r"^ {0,3}(`{3,}|~{3,})", line)
        if fence:
            if marker and marker[1].startswith(fence):
                fence = None
        elif marker:
            fence = marker[1]
        else:
            yield number, line


def anchors(lines):
    used = set()
    for _, line in lines:
        heading = re.match(r"^#{1,6}\s+(.+)", line)
        if heading:
            title = re.sub(r"\[([^]]+)\]\([^)]+\)", r"\1", heading[1])
            base = re.sub(r"[^\w -]", "", title.strip().lower()).replace(" ", "-")
            slug = base
            suffix = 0
            while slug in used:
                suffix += 1
                slug = f"{base}-{suffix}"
            used.add(slug)
    return used


def check_links(pages, files):
    headings = {path: anchors(lines) for path, lines in pages.items()}
    for path, lines in pages.items():
        for number, line in lines:
            plain = re.sub(r"`+([^`]+)`+", "code", line)
            for match in re.finditer(r"\]\(<?([^\s)>]+)>?(?:\s+[^)]*)?\)", plain):
                url = urlsplit(match[1])
                if url.scheme or url.netloc:
                    continue
                target = path
                if url.path:
                    target = Path(os.path.normpath(path.parent / unquote(url.path)))
                if target not in files and not (target.is_dir() and any(
                    target in file.parents for file in files
                )):
                    yield f"{path}:{number}: missing file {match[1]}"
                elif url.fragment and target in headings:
                    if unquote(url.fragment) not in headings[target]:
                        yield f"{path}:{number}: missing heading {match[1]}"


def quick_start():
    readme = Path("README.md").read_text(encoding="utf-8")
    section = readme.split("## Quick start\n", 1)[1].split("\n## ", 1)[0]
    code = section.split("```go\n", 1)[1].split("\n```", 1)[0]
    expected = re.findall(r"^\s*// Output: (.+)$", code, re.M)
    if len(expected) != 1:
        raise SystemExit("Quick start requires one expected output line")
    Path(".tmp").mkdir(exist_ok=True)
    with tempfile.TemporaryDirectory(dir=Path(".tmp").resolve(), prefix="docs-") as work:
        source = Path(work, "main.go")
        source.write_text(code, encoding="utf-8")
        result = subprocess.run(
            ["go", "run", str(source)], check=True, text=True, stdout=subprocess.PIPE,
            env=dict(os.environ, TMPDIR=work, GOTMPDIR=work),
        )
        if result.stdout != expected[0] + "\n":
            raise SystemExit(f"Quick start expected {expected[0]!r}, got {result.stdout!r}")


def main():
    names = subprocess.check_output(["git", "ls-files", "-z"]).decode().split("\0")
    files = {Path(name) for name in names if name and Path(name).is_file()}
    pages = {}
    errors = []
    for path in sorted(files):
        data = path.read_bytes()
        if b"\0" in data:
            continue
        if len(data.splitlines()) > 500:
            errors.append(f"{path}: exceeds 500 lines")
        if path.suffix == ".md":
            pages[path] = list(markdown(data.decode()))
    errors.extend(check_links(pages, files))
    if errors:
        raise SystemExit("\n".join(errors))
    quick_start()
    print(f"Checked {len(files)} files, {len(pages)} Markdown pages and Quick start.")


if __name__ == "__main__":
    main()
