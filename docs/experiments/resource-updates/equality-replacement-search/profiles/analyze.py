import collections,json,re,subprocess,sys
from pathlib import Path
path=Path(sys.argv[1]);header=re.compile(r'^M=(-?\d+) P=(-?\d+) G=(-?\d+) (\w+) Time=(\d+)(.*)')
created=[];states={};segments=collections.defaultdict(list);last=0

def event(line,body):
 global last
 match=header.match(line)
 if not match:return
 _,_,_,kind,ts,fields=match.groups();ts=int(ts);last=ts
 if kind!='StateTransition':return
 transition=re.search(r'GoID=(\d+) (\w+)->(\w+) Reason="([^"]*)"',fields)
 if not transition:return
 gid,old,new,why=transition.groups();gid=int(gid)
 if old=='NotExist' and new=='Runnable' and 'startContentionReaders.func1'in body:created.append((ts,gid))
 previous=states.get(gid)
 woke=False
 if previous:
  start,state,reason,mutex,from_mutex=previous
  if old!='Undetermined'and state!=old:raise RuntimeError(('state discontinuity',gid,state,old))
  if ts>start:segments[gid].append(dict(start_ns=start,end_ns=ts,state=state,reason=reason,search_mutex=mutex,after_search_mutex=from_mutex))
  woke=state=='Waiting'and mutex and new=='Runnable'
 mutex=new=='Waiting'and 'searchBatch'in body and 'RWMutex'in body
 states[gid]=(ts,new,why,mutex,woke)

process=subprocess.Popen(['go','tool','trace','-d=parsed',str(path)],stdout=subprocess.PIPE,stderr=subprocess.PIPE,text=True)
current=None;body=[]
for line in process.stdout:
 if header.match(line):
  if current is not None:event(current,''.join(body))
  current=line;body=[]
 else:body.append(line)
if current is not None:event(current,''.join(body))
error=process.stderr.read();code=process.wait()
if code:raise RuntimeError(error)
created.sort();assert len(created)>=6 and len(created)%6==0,len(created)
selected=created[-6:];phase={'idle':[gid for _,gid in selected[:3]],'busy':[gid for _,gid in selected[3:]]}

def summary(values):
 if not values:return {'count':0}
 values=sorted(values);n=len(values)
 return dict(count=n,total_ms=sum(values)/1e6,p50_ms=values[int((n-1)*.5)]/1e6,p99_ms=values[int((n-1)*.99)]/1e6,max_ms=values[-1]/1e6)
output={'reader_goroutines_created':len(created),'phases':{}}
for name,gids in phase.items():
 totals=collections.Counter();parked=[];resumed=[];all_runnable=[];workers=[]
 for gid in gids:
  entries=segments[gid];start=next(ts for ts,g in created if g==gid)
  assert entries and entries[0]['start_ns']==start
  assert states[gid][1]=='NotExist',(gid,states[gid])
  end=states[gid][0]
  assert sum(e['end_ns']-e['start_ns']for e in entries)==end-start
  workers.append(dict(goroutine=gid,start_ns=start,end_ns=end))
  for entry in entries:
   duration=entry['end_ns']-entry['start_ns'];totals[entry['state']]+=duration
   if entry['search_mutex']:parked.append(duration)
   if entry['state']=='Runnable':
    all_runnable.append(duration)
    if entry['after_search_mutex']:resumed.append(duration)
 output['phases'][name]=dict(workers=workers,state_total_ms={k:v/1e6 for k,v in totals.items()},search_mutex_park=summary(parked),runnable_after_mutex=summary(resumed),all_runnable=summary(all_runnable))
(path.parent/'reader-states.json').write_text(json.dumps(output,indent=2)+'\n')
print(path.parent.name,json.dumps(output['phases']['busy']))
