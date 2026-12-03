import bisect,collections,json,re,subprocess,sys,math
from pathlib import Path
path=Path(sys.argv[1]);out=path.parent
line_re=re.compile(r'^M=(-?\d+) P=(-?\d+) G=(-?\d+) (\w+) Time=(\d+)(.*)')
open_regions=collections.defaultdict(list);regions=collections.defaultdict(list)
open_ranges=collections.defaultdict(list);ranges=collections.defaultdict(list)
states={};segments=collections.defaultdict(list);last=0
command=['go','tool','trace','-d=parsed',str(path)]
process=subprocess.Popen(command,stdout=subprocess.PIPE,stderr=subprocess.PIPE,text=True)
for line in process.stdout:
 match=line_re.match(line)
 if not match:continue
 _,_,gid,kind,ts,fields=match.groups();gid=int(gid);ts=int(ts);last=ts
 if kind in ('RegionBegin','RegionEnd'):
  name=re.search(r'Type="([^"]*)"',fields).group(1);key=(gid,name)
  if kind=='RegionBegin':open_regions[key].append(ts)
  elif open_regions[key]:regions[key].append((open_regions[key].pop(),ts))
 elif kind=='StateTransition' and 'GoID='in fields:
  m=re.search(r'GoID=(\d+) (\w+)->(\w+) Reason="([^"]*)"',fields)
  if not m:continue
  ident,old,new,reason=m.groups();ident=int(ident)
  if ident in states:
   begin,state,why=states[ident]
   if ts>begin:segments[ident].append((begin,ts,state,why))
  states[ident]=(ts,new,reason)
 elif kind in ('RangeBegin','RangeActive','RangeEnd'):
  m=re.search(r'Name="([^"]*)" Scope=(.*?)(?: Attributes=|$)',fields)
  if not m:continue
  name,scope=m.groups();key=(name,scope)
  if kind in ('RangeBegin','RangeActive'):
   if not open_ranges[key]:open_ranges[key].append(ts)
  elif open_ranges[key]:ranges[key].append((open_ranges[key].pop(),ts))
error=process.stderr.read();code=process.wait()
if code:raise RuntimeError(error)
for ident,(begin,state,why)in states.items():
 if last>begin:segments[ident].append((begin,last,state,why))

def overlap(a,b,intervals):
 return sum(max(0,min(b,end)-max(a,start))for start,end in intervals if start<b and end>a)
def quantiles(values):
 if not values:return {'count':0}
 values=sorted(values);n=len(values)
 return dict(count=n,p50_ms=values[int((n-1)*.5)]/1e6,p99_ms=values[int((n-1)*.99)]/1e6,p999_ms=values[int((n-1)*.999)]/1e6,max_ms=values[-1]/1e6)
stw=sorted(pair for (name,_),pairs in ranges.items() if name.startswith('stop-the-world') for pair in pairs)
writer_wait=sorted(pair for (_,name),pairs in regions.items() if name=='Writer.RWMutex' for pair in pairs)
writer_publish=sorted(pair for (_,name),pairs in regions.items() if name=='Writer.Publish' for pair in pairs)
rows=[]
for (gid,name),calls in regions.items():
 if name!='Search':continue
 waits=sorted(regions[(gid,'Search.RLock')]);executions=sorted(regions[(gid,'Search.Execute')])
 wait_starts=[a for a,_ in waits];exec_starts=[a for a,_ in executions]
 state_segments=segments[gid];state_starts=[a for a,_,_,_ in state_segments]
 assists=sorted(pair for (r,scope),pairs in ranges.items() if r=='GC mark assist' and scope==f'Goroutine({gid})' for pair in pairs)
 for start,end in calls:
  wi=bisect.bisect_left(wait_starts,start);ei=bisect.bisect_left(exec_starts,start)
  if wi==len(waits)or ei==len(executions):continue
  ws,we=waits[wi];es,ee=executions[ei]
  if not(start<=ws<=we<=end and start<=es<=ee<=end):continue
  row=dict(goroutine=gid,start_ns=start,end_ns=end,total_ns=end-start,lock_wait_ns=we-ws,execute_ns=ee-es)
  state_time=collections.Counter();wait_reasons=collections.Counter()
  si=max(0,bisect.bisect_right(state_starts,es)-1)
  while si<len(state_segments)and state_segments[si][0]<ee:
   a,b,state,why=state_segments[si];duration=max(0,min(b,ee)-max(a,es))
   state_time[state]+=duration
   if state=='Waiting':wait_reasons[why]+=duration
   si+=1
  if sum(state_time.values())!=ee-es:raise RuntimeError('incomplete Search execution state coverage')
  row['execute_states_ns']=dict(state_time);row['execute_wait_reasons_ns']=dict(wait_reasons)
  lock_states=collections.Counter();lock_reasons=collections.Counter()
  si=max(0,bisect.bisect_right(state_starts,ws)-1)
  while si<len(state_segments)and state_segments[si][0]<we:
   a,b,state,why=state_segments[si];duration=max(0,min(b,we)-max(a,ws))
   lock_states[state]+=duration
   if state=='Waiting':lock_reasons[why]+=duration
   si+=1
  if sum(lock_states.values())!=we-ws:raise RuntimeError('incomplete Search lock state coverage')
  row['lock_states_ns']=dict(lock_states);row['lock_wait_reasons_ns']=dict(lock_reasons)

  row['gc_assist_overlap_ns']=overlap(es,ee,assists);row['stw_overlap_ns']=overlap(es,ee,stw)
  row['reader_wait_writer_wait_overlap_ns']=overlap(ws,we,writer_wait)
  row['reader_wait_publication_overlap_ns']=overlap(ws,we,writer_publish)
  rows.append(row)
summary={'search_total':quantiles([r['total_ns']for r in rows]),'search_lock_wait':quantiles([r['lock_wait_ns']for r in rows]),'search_execute':quantiles([r['execute_ns']for r in rows]),'writer_regions':{},'gc_stw_total_ms':sum(b-a for a,b in stw)/1e6,'parse_caveat':'Go Running is wall time in the Running state, not measured CPU time. GC assist/STW are overlapping labels, not additive categories. Diagnostic tracing perturbs performance.'}
segment_starts={gid:[a for a,_,_,_ in values]for gid,values in segments.items()}
writer_names=['Writer.Prepare','Writer.RWMutex','Writer.Publish','Writer.Yield','Writer.Maintenance']
writer_names+=sorted({name for _,name in regions if name.startswith('Writer.Stage.')})
for name in writer_names:
 calls=[(gid,a,b)for (gid,n),pairs in regions.items()if n==name for a,b in pairs]
 stats=quantiles([b-a for _,a,b in calls]);state_totals=collections.Counter();reason_totals=collections.Counter()
 for gid,start,end in calls:
  intervals=segments[gid];starts=segment_starts[gid]
  pos=max(0,bisect.bisect_right(starts,start)-1);covered=0
  while pos<len(intervals)and intervals[pos][0]<end:
   a,b,state,why=intervals[pos];duration=max(0,min(b,end)-max(a,start));covered+=duration
   state_totals[state]+=duration
   if state=='Waiting':reason_totals[why]+=duration
   pos+=1
  if covered!=end-start:raise RuntimeError('incomplete writer region state coverage')
 stats['state_mean_ms']={k:v/max(1,len(calls))/1e6 for k,v in state_totals.items()}
 stats['wait_reason_mean_ms']={k:v/max(1,len(calls))/1e6 for k,v in reason_totals.items()}
 summary['writer_regions'][name]=stats
for label,subset in [('all',rows),('slowest_1_percent',sorted(rows,key=lambda r:r['total_ns'])[-max(1,math.ceil(len(rows)*.01)):])]:
 total=sum(r['total_ns']for r in subset);count=len(subset)
 fields=['total_ns','lock_wait_ns','execute_ns','gc_assist_overlap_ns','stw_overlap_ns','reader_wait_writer_wait_overlap_ns','reader_wait_publication_overlap_ns']
 stats={key+'_mean_ms':sum(r[key]for r in subset)/max(1,count)/1e6 for key in fields}
 stats['count']=count;stats['lock_wait_share']=sum(r['lock_wait_ns']for r in subset)/max(1,total)
 state=collections.Counter();reasons=collections.Counter()
 for r in subset:state.update(r['execute_states_ns']);reasons.update(r['execute_wait_reasons_ns'])
 stats['execute_state_mean_ms']={k:v/max(1,count)/1e6 for k,v in state.items()}
 stats['execute_wait_reason_mean_ms']={k:v/max(1,count)/1e6 for k,v in reasons.items()}
 state=collections.Counter();reasons=collections.Counter()
 for r in subset:state.update(r['lock_states_ns']);reasons.update(r['lock_wait_reasons_ns'])
 stats['lock_state_mean_ms']={k:v/max(1,count)/1e6 for k,v in state.items()}
 stats['lock_wait_reason_mean_ms']={k:v/max(1,count)/1e6 for k,v in reasons.items()}

 summary[label]=stats
(out/'phases.json').write_text(json.dumps(summary,indent=2)+'\n')
(out/'search-calls.jsonl').write_text(''.join(json.dumps(r)+'\n'for r in rows))
print(path.parent.name,json.dumps(summary['search_total']),flush=True)
