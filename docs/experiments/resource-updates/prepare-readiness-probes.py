"""Add matched cumulative writer timing to two disposable revision worktrees."""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("--before", required=True, help="baseline Git revision")
parser.add_argument("--after", required=True, help="candidate Git revision")
parser.add_argument("--output", type=Path, required=True)
args = parser.parse_args()
root = Path(subprocess.check_output(["git", "rev-parse", "--show-toplevel"], text=True).strip())
args.output = args.output.resolve()
args.output.mkdir(parents=True, exist_ok=True)
bridge = '''package ruleix
import ("time";"testing")
func(ix *Index[C,ID]) TestPublicationDurations() (time.Duration,time.Duration) {
 ix.writers.Lock();defer ix.writers.Unlock()
 return ix.testReadinessWait,ix.testReadinessHold
}
func TestReadinessProbeCountersAreCumulative(t *testing.T) {
 ix,err:=New[int,int](Include(func(v int)(int,bool){return v,true})).Build()
 if err!=nil {t.Fatal(err)}
 if err=ix.Upsert([]int{1},[][]int{{1}});err!=nil {t.Fatal(err)}
 wait,hold:=ix.TestPublicationDurations()
 if hold<=0 {t.Fatal("missing initial publication")}
 if err=ix.Upsert([]int{1},[][]int{{1}});err!=nil {t.Fatal(err)}
 sameWait,sameHold:=ix.TestPublicationDurations()
 if sameWait!=wait||sameHold!=hold {t.Fatal("unchanged batch changed cumulative counters")}
 if err=ix.Upsert([]int{1},[][]int{{2}});err!=nil {t.Fatal(err)}
 nextWait,nextHold:=ix.TestPublicationDurations()
 if nextWait<wait||nextHold<=hold {t.Fatal("publication counters did not accumulate")}
}
'''
metadata = {}
for version in ("before", "after"):
    directory = args.output / version
    revision = getattr(args, version)
    subprocess.run(["git", "worktree", "add", "--detach", str(directory), revision], cwd=root, check=True)
    path = directory / "builder.go"
    source = path.read_text().replace('import (', 'import (\n"time"', 1)
    marker = "type Index[C any, ID comparable] struct {"
    assert source.count(marker) == 1
    source = source.replace(marker, marker + "\n testReadinessWait, testReadinessHold time.Duration\n testReadinessStart time.Time")
    path.write_text(source)
    path = directory / "index_mutation.go"
    source = path.read_text().replace('import (', 'import (\n"time"', 1)
    assert source.count("ix.mu.Lock()") == 2
    source = source.replace("ix.mu.Lock()", "testWaitStart := time.Now()\n ix.mu.Lock()\n"
                            "ix.testReadinessWait += time.Since(testWaitStart)\n ix.testReadinessStart = time.Now()")
    path.write_text(source)
    path = directory / "index_inverse_publication.go"
    source = path.read_text()
    if 'import (' in source:
        source = source.replace('import (', 'import (\n"time"', 1)
    else:
        source = source.replace('import "github.com/RoaringBitmap/roaring/v2"',
                                'import ("github.com/RoaringBitmap/roaring/v2";"time")')
    assert source.count("ix.mu.Unlock()") == 1
    source = source.replace("ix.mu.Unlock()", "ix.testReadinessHold += time.Since(ix.testReadinessStart)\n ix.mu.Unlock()")
    path.write_text(source)
    (directory / "readiness_probe_test.go").write_text(bridge)
    subprocess.run(["gofmt", "-w", "builder.go", "index_mutation.go", "index_inverse_publication.go",
                    "readiness_probe_test.go"], cwd=directory, check=True)
    binary = args.output / (version + ".test")
    subprocess.run(["go", "test", "-c", "-o", str(binary)], cwd=directory, check=True)
    subprocess.run([str(binary), "-test.run=^TestReadinessProbeCountersAreCumulative$", "-test.count=1"], check=True)
    metadata[version] = dict(revision=revision, binary_sha256=hashlib.sha256(binary.read_bytes()).hexdigest())
(args.output / "metadata.json").write_text(json.dumps(metadata, indent=2) + "\n")
