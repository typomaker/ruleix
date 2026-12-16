"""Generate one paired Go test binary from three independent production packages."""
from pathlib import Path
import shutil
import subprocess
import sys

here = Path(__file__).resolve().parent
repo = here.parents[2]
target = Path(sys.argv[1]).resolve()
target.mkdir(parents=True, exist_ok=False)
versions = ['v0.10.1', 'v0.10.15', sys.argv[2] if len(sys.argv) > 2 else 'HEAD']
for name in ['go.mod', 'go.sum']:
    shutil.copy(repo / name, target)
for name in ['dump_schema', 'dump_workload', 'batch', 'batch_cohort', 'batch_stream', 'batch_stream_checks',
             'public_oracle', 'public_digest', 'public_benchmark']:
    shutil.copy(repo / ('production_' + name + '_test.go'), target)
(target / 'heap_test.go').write_text('''package ruleix_test
import "runtime"
func heapAlloc() uint64 { var m runtime.MemStats; runtime.ReadMemStats(&m); return m.HeapAlloc }
''')
shutil.copy(here.parent / 'ten-million-memory/scale_model_test.go.txt', target / 'scale_model_test.go')
schema = (repo / 'production_dump_schema_test.go').read_text()
schema = schema[schema.index('func productionDumpBetween('):schema.index('func compareProductionDumpVersion(')]
template = (here / 'paired_test.go.txt').read_text()
start = template.index('func makeProduction')
end = template.index('// End factories')
factories = schema + template[start:end]
generated = []
for k, rev in enumerate(versions):
    alias = 'rev' + str(k)
    out = target if k == 2 else target / alias
    out.mkdir(exist_ok=True)
    names = subprocess.check_output(['git', 'ls-tree', '--name-only', rev], cwd=repo, text=True)
    for name in names.splitlines():
        if name.endswith('.go') and not name.endswith('_test.go'):
            data = subprocess.check_output(['git', 'show', rev + ':' + name], cwd=repo)
            (out / name).write_bytes(data)
    (out / 'local_probe.go').write_text('''package ruleix
func (ix *Index[C, ID]) ProbeLocal(q []C, dst [][]ID) bool {
    return ix.searchBatch(q, dst, batchLocal, nil)
}
''')
    if k == 2:
        factories = factories[factories.index('func makeProduction'):]
    part = factories.replace('ruleix.', alias + '.')
    for symbol in ['makeProduction', 'makeScaled', 'makeSynthetic', 'productionDumpBetween',
                   'productionDumpSchema', 'productionDumpAbsent']:
        if k != 2 or symbol.startswith('make'):
            part = part.replace(symbol, symbol + str(k))
    generated.append(part)
(target / 'paired_test.go').write_text(template[:start] + '\n'.join(generated) + template[end:])
subprocess.run(['go', 'test', '-c', '-o', 'paired.test', '.'], cwd=target, check=True)
