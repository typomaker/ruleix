"""Verify archived bytes, compression, Python syntax and text-file limits."""
import ast
import base64
import gzip
import hashlib
import json
from pathlib import Path

root = Path(__file__).resolve().parent
manifest = json.loads((root / "sha256.json").read_text())
for name, expected in manifest.items():
    path = root / name
    data = path.read_bytes()
    assert hashlib.sha256(data).hexdigest() == expected, name
    if path.suffix == ".gz":
        gzip.decompress(data)
    else:
        assert len(data.splitlines()) <= 500, name
    if name.endswith(".patch.gz.b64"):
        gzip.decompress(base64.b64decode(data))
    if path.suffix == ".py":
        ast.parse(data, filename=name)
print("Verified", len(manifest), "archived artifacts.")
