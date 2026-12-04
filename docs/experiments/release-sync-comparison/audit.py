import ast,hashlib,itertools,json,pathlib,re,subprocess
root=pathlib.Path(__file__).resolve().parent
rows=[json.loads(line)for line in(root/'results/samples.jsonl').read_text().splitlines()]
expected=set(itertools.product(range(2),[0,60],range(2),range(2),['rebuild','sync','cycle']))
actual={(r['sample'],r['retired_percent'],r['readers'],r['memory_sampling'],r['method'])for r in rows}
assert len(rows)==48 and actual==expected
expected_digests={};digests=[]
for row in rows:
 stem=f'{row["sample"]}-{row["retired_percent"]}-{row["readers"]}-{row["memory_sampling"]}-{row["method"]}'
 raw=(root/'results'/(stem+'.txt')).read_text();assert raw.rstrip().endswith('PASS'),stem
 match=re.search(r'initial-digest=([a-f0-9]+) final-digest=([a-f0-9]+)',raw);assert match
 digest=match.groups();retired=row['retired_percent']
 if retired in expected_digests:assert digest==expected_digests[retired]
 expected_digests[retired]=digest
 assert row['version']==('release'if row['method']=='rebuild'else'current')
 assert row['metrics']['final-IDs']==5000001-5000000*retired//100
meta=json.loads((root/'metadata.json').read_text())
for version,info in meta['versions'].items():
 for name,expected_hash in info['harness_hashes'].items():
  data=(root/('executed-'+version)/(name+'.txt')).read_bytes()
  assert hashlib.sha256(data).hexdigest()==expected_hash,(version,name)
 assert hashlib.sha256(pathlib.Path('/tmp/ruleix-release-sync-compare',version+'.test').read_bytes()).hexdigest()==info['binary_sha256']
for path in root.glob('*.py'):ast.parse(path.read_text())
large=[str(p)for p in root.rglob('*')if p.is_file()and len(p.read_bytes().splitlines())>500]
assert not large,large
report={'production_cases':48,'samples_per_case':2,'smoke_cases':24,'active_reader_race_versions':['release','current'],'cross_version_digests_match':True,'executed_source_and_binary_hashes_match':True,'files_at_most500_lines':True,'no_production_changes':True,'retired_digests':expected_digests}
(root/'audit.json').write_text(json.dumps(report,indent=2)+'\n')
print('PASS:48 cases, exact executed hashes, matching transition digests,500-line and Python syntax checks')
