"""Verify retrospective release source identities without rerunning unchanged code."""
import hashlib,json,re,subprocess
from pathlib import Path
P=Path(__file__).resolve().parents[3] if Path(__file__).parent.name=='optimization-tags-20261208' else Path.cwd()
M=P/'docs/releases/optimization-tags-20261208/manifest.json'
def git(*args):return subprocess.check_output(['git',*args],cwd=P)
def sources(sha):
 return {p:hashlib.sha256(git('show',sha+':'+p)).hexdigest() for p in git('ls-tree','-r','--name-only',sha).decode().splitlines() if '/' not in p and p.endswith('.go') and not p.endswith('_test.go')}
data=json.loads(M.read_text());previous=data['baseline'];records=[]
module={p:git('show',data['original_head']+':'+p) for p in ['go.mod','go.sum']}
for row in data['releases']:
 sha=row['source_commit'];subprocess.run(['git','merge-base','--is-ancestor',previous,sha],cwd=P,check=True)
 expected=row['production_sha256'];assert sources(sha)==expected,row['version']
 accepted=json.loads((P/row['acceptance_manifest']).read_text());assert accepted['candidate']['production_sha256']==expected,row['version']
 for name,content in module.items():assert git('show',sha+':'+name)==content,(row['version'],name)
 records.append({'version':row['version'],'source_commit':sha,'production_files':len(expected),'accepted_manifest':row['acceptance_manifest'],'exact_match':True});previous=sha
assert sources('HEAD')==data['releases'][-1]['production_sha256']
for p in ['CHANGELOG.md','CHANGELOG-ARCHIVE.md','docs/optimization-release-checkpoints.md']:
 path=P/p;assert len(path.read_text().splitlines())<=500,p
 for target in re.findall(r'\[[^\]]+\]\(([^)]+)\)',path.read_text()):
  if re.match(r'[A-Za-z]+:',target) or target.startswith('#'):continue
  assert (path.parent/target.split('#')[0]).exists(),(p,target)
subprocess.run(['git','diff','--check'],cwd=P,check=True)
print(json.dumps({'unchanged_production_source':True,'unchanged_module_files':True,'ancestor_order':True,'markdown_links_and_line_limits':True,'checkpoints':records}))
