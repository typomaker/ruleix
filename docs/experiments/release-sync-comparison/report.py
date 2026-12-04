import json,pathlib
root=pathlib.Path(__file__).resolve().parent
summary={p.stem:json.loads(p.read_text())for p in(root/'results/summary').glob('*.json')}
def metrics(retired,readers,memory,method):return summary[f'{retired}-{readers}-{memory}']['methods'][method]['metrics']
lines=['\n## Results\n','All48 production transitions pass; every control has two balanced process\nobservations.24 small-fixture transitions and both active-reader race controls\npass. Initial/final result digests match across versions and methods.\n','Durations below come only from normal, unsampled runs. Values are medians\nof two runs; percentiles are run percentiles, not pooled distributions.\n','| Final set / mode | Release full Build s | Sync-only s | Complete Upsert+Sync s |\n| --- | ---: | ---: | ---: |\n']
for retired in [60,0]:
 for readers in [0,1]:
  label=('5M to2M'if retired else'5M to5M')+(', three readers'if readers else', isolated')
  vals=[metrics(retired,readers,0,m)['operation-us']/1e6 for m in ['rebuild','sync','cycle']]
  lines.append('| '+label+' | '+' | '.join(f'{v:.3f}'for v in vals)+' |\n')
lines+=['\nSync-only preparation is excluded from that operation: it takes public Upsert\nbatches over every surviving ID before timing. Complete-cycle figures include\nthat work and do not insert a forced GC between feed and Sync.\n','\n| Final set | Release collected heap above fixture MB | Current MB |\n| --- | ---: | ---: |\n']
for retired in [60,0]:
 a=metrics(retired,0,0,'rebuild');b=metrics(retired,0,0,'cycle')
 lines.append(f'| {"2M"if retired else"5M"} | {a["final-index-over-fixture-B"]/1e6:.2f} | {b["final-index-over-fixture-B"]/1e6:.2f} |\n')
lines+=['\nThe loaded5M state is130.68MB above fixture for the release versus308.27MB\nfor current (about2.36times). The final2M state is100.47/229.98MB (2.29times).\nThese include request pools and validation buffers, held consistently across\nthe operation; input alone is approximately1.4095GB in each process. MB/GB here\nare decimal units. This is materially different from the earlier+0.28% figure,\nwhich compared current against an already mutable0997375, not v0.10.1.\n','\n### Sampled peak heap\n','Only separate memory-diagnostic runs contribute to this table. It reports\nabsolute process heap including the same1.4095GB input fixture, not RSS or a\nproven peak bound. Sampling changes timing, so sampled duration/latency values\nare deliberately excluded from timing conclusions.\n','\n| Final set / mode | Release Build peak GB | Sync-only peak GB | Complete cycle peak GB |\n| --- | ---: | ---: | ---: |\n']
for retired in [60,0]:
 for readers in [0,1]:
  label=('2M'if retired else'5M')+(', three readers'if readers else', isolated')
  vals=[metrics(retired,readers,1,m)['observed-peak-heap-B']/1e9 for m in ['rebuild','sync','cycle']]
  lines.append('| '+label+' | '+' | '.join(f'{v:.3f}'for v in vals)+' |\n')
lines+=['\nFor the2M isolated transition, peak above the fixture is about467MB for\nrelease rebuild,570MB for Sync-only and1,916MB for the complete current cycle.\nWith readers, the complete current cycle has a lower observed peak despite\nits larger collected footprint; reader throughput/allocation and GC headroom\ncontribute to whole-process measurements. These are not just copied-index bytes.\n','\n### Search during the operation\n','\n| Final set, three readers | Release Build p99 ms | Sync-only p99 ms | Complete cycle p99 ms |\n| --- | ---: | ---: | ---: |\n']
for retired in [60,0]:
 vals=[metrics(retired,1,0,m)['search-p99-us']/1000 for m in ['rebuild','sync','cycle']]
 lines.append('| '+('2M'if retired else'5M')+' | '+' | '.join(f'{v:.3f}'for v in vals)+' |\n')
lines+=['\nBoth strategies allow Search to continue: the release builds a different index\nwhile readers retain the old one; current publishes shared immutable versions.\nThe complete code versions also have different Search kernels. These results\ntherefore do not isolate Sync or removal of a writer lock as the sole cause of\nthe Search difference. Raw maxima, counts and allocations remain in results.\n','\n## Interpretation\n','The full-refresh workload does not currently show a general RAM or total-time\nadvantage for incremental synchronization over the release. Sync-only is a\ncleanup phase, not a substitute for measuring generation ingestion. Current\nhas faster Search on this fixture and supports immediately visible partial\nupdates, but its persistent update bookkeeping is a substantial cost.\n','Source inspection shows a persistent map[ID]uint32 slots table and reverse\nbookkeeping absent from the immutable released Index. Compaction calls\nclear(ix.slots) and repopulates that same table rather than constructing a\nsmaller replacement. The earlier isolated5M UUID-to-slot map control measured\n178.59MB for a native map, consistent with the large loaded-state difference;\nthis is component evidence, not a new per-object heap-profile attribution.\n[Existing component control](atomic-publication/adaptive-dictionary-storage/summary.json)\nis linked relative to the experiment directory below.\n','No implementation is changed or automatically rejected by this comparison.\nThe previous mutable-baseline memory claim must not be used as evidence of\nsavings against the released immutable-index/full-rebuild workflow.\n']
p=root.parent.parent/'release-sync-comparison.md'
previous=p.read_text()
prefix=previous.split('\n## Results\n',1)[0].split('\n## Results\n\n',1)[0]
verification=''
if '\n## Verification and reproducibility' in previous:
 verification=previous[previous.index('\n## Verification and reproducibility'):].split('\n## Results',1)[0]
generated=''.join(lines)
generated=generated.replace('[Existing component control](atomic-publication/adaptive-dictionary-storage/summary.json)\nis linked relative to the experiment directory below.','[Existing component control](experiments/atomic-publication/adaptive-dictionary-storage/summary.json).')
generated=generated.replace('All48','All 48').replace('observations.24','observations. 24').replace('5M to2M','5M to 2M').replace('5M to5M','5M to 5M').replace('loaded5M','loaded 5M').replace('final2M','final 2M').replace('the2M','the 2M').replace('isolated5M','isolated 5M')
output=[]
for line in (prefix+generated+verification).splitlines():
 if not line.strip():
  if output and output[-1]:output.append('')
  continue
 if line.startswith('##'):
  if output and output[-1]:output.append('')
  output.extend([line,''])
 elif line.startswith('|') and output and output[-1] and not output[-1].startswith('|'):
  output.extend(['',line])
 else:output.append(line)
p.write_text('\n'.join(output).rstrip()+'\n')
print('Wrote final matched comparison tables')
