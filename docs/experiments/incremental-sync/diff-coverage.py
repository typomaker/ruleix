"""Report executable changed-line coverage against HEAD from a Go coverprofile."""
import re,subprocess,pathlib,collections,sys
changed=collections.defaultdict(set)
p=None
for l in subprocess.check_output(['git','diff','HEAD','--unified=0','--','*.go'],text=True).splitlines():
 if l.startswith('+++ b/'):p=l[6:]
 elif l.startswith('@@') and p:
  m=re.search(r'\+(\d+)(?:,(\d+))?',l);a=int(m[1]);n=int(m[2] or 1);changed[p].update(range(a,a+n))
for p in subprocess.check_output(['git','ls-files','--others','--exclude-standard'],text=True).splitlines():
 if p.endswith('.go'):changed[p].update(range(1,len(pathlib.Path(p).read_text().splitlines())+1))
covered=collections.defaultdict(dict)
for l in pathlib.Path(sys.argv[1]).read_text().splitlines()[1:]:
 loc,stmts,hits=l.rsplit(' ',2);p,span=loc.rsplit(':',1);p=p.removeprefix('github.com/typomaker/ruleix/');a,b=span.split(',');start=int(a.split('.')[0]);end=int(b.split('.')[0])
 for n in range(start,end+1):
  if n in changed.get(p,set()):covered[p][n]=covered[p].get(n,False) or int(hits)>0
alln=hit=0
for p,lines in covered.items():
 n=len(lines);h=sum(lines.values());alln+=n;hit+=h
 if h<n:print(f'{p}: {h}/{n} ({h/n:.1%}), uncovered: '+','.join(str(k) for k,v in lines.items() if not v))
print(f'TOTAL {hit}/{alln}: {hit/alln:.2%}')
