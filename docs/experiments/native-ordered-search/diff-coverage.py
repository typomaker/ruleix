import difflib,json,subprocess,re,sys
from pathlib import Path
artifacts=Path(sys.argv[2]) if len(sys.argv)>2 else Path(__file__).parent
repo=Path.cwd();base='ca9231cc5db97bfa6d3a073ceaf57f3e5bc00836';changed={}
for p in repo.glob('*.go'):
 if p.name.endswith('_test.go'):continue
 old=subprocess.run(['git','show',base+':'+p.name],capture_output=True,text=True)
 a=old.stdout.splitlines() if old.returncode==0 else [];b=p.read_text().splitlines();lines=set()
 for tag,x,y,start,end in difflib.SequenceMatcher(a=a,b=b,autojunk=False).get_opcodes():
  if tag in ['insert','replace']:lines.update(range(start+1,end+1))
 if lines:changed[p.name]=lines
blocks=[];line_counts={}
for row in Path(sys.argv[1]).read_text().splitlines()[1:]:
 loc,n,count=row.split();name,span=loc.split(':');name=name.removeprefix('github.com/typomaker/ruleix/');start,end=span.split(',');lo,hi=int(start.split('.')[0]),int(end.split('.')[0]);n,count=int(n),int(count)
 touched=changed.get(name,set())&set(range(lo,hi+1))
 if not touched or n==0:continue
 blocks.append({'file':name,'span':span,'statements':n,'covered':bool(count)})
 for line in touched:line_counts[(name,line)]=max(line_counts.get((name,line),0),count)
covered=sum(b['statements'] for b in blocks if b['covered']);total=sum(b['statements'] for b in blocks)
missing=[]
for (name,line),count in line_counts.items():
 text=(repo/name).read_text().splitlines()[line-1].strip()
 if count==0 and text and not text.startswith('//') and text not in ['}', '})', '},', ')', '):']:
  missing.append({'file':name,'line':line,'source':text})
executable=json.loads((artifacts/'executable-lines.json').read_text())
eligible={(name,line):count for (name,line),count in line_counts.items() if line in executable.get(name,[])}
line_total=len(eligible);line_covered=sum(count>0 for count in eligible.values())
result={'baseline':base,'covered_executable_lines':line_covered,'changed_executable_lines':line_total,'line_percent':round(100*line_covered/line_total,2),'covered_statements':covered,'changed_statements':total,'statement_percent':round(covered/total*100,2),'missing_lines':missing,'blocks':blocks}
(artifacts/'diff-coverage.json').write_text(json.dumps(result,indent=2)+'\n')
print('Changed executable lines',line_covered,line_total,result['line_percent'])
print('Changed statements',covered,total,result['statement_percent'])
for m in missing:print(f"{m['file']}:{m['line']} {m['source']}")
