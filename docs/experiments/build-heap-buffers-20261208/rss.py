"""Derive RSS summaries from positive live-stage samples; preserve all raw records.

The original collector can record a terminal zero after the child exits while its
stage file still says retained. A zero is not evidence that a live process uses
no memory. This postprocessor excludes zeros, never rewrites the raw measurements,
and labels the result as last positive stage sample, not an exact final RSS.
"""
import json,statistics
from pathlib import Path
R=Path('/private/tmp/ruleix-build-heap-experiments-20261208');records=[]
for label in ['candidate1-fused-valid','candidate2']:
 for x in json.loads((R/label/'memory/results.json').read_text()):
  retained=[s for s in x['rss_samples'] if s['stage']=='retained'];positive=[s for s in retained if s['rss_bytes']>0]
  active=[s['rss_bytes'] for s in x['rss_samples'] if s['stage']=='active' and s['rss_bytes']>0]
  records.append({'series':label,'label':x['label'],'variant':x['variant'],'scenario':x['scenario'],'raw_after_gc_bytes':x['rss_after_gc_bytes'],'last_positive_after_gc_bytes':positive[-1]['rss_bytes'] if positive else None,'observed_active_peak_positive_bytes':max(active) if active else None,'excluded_zero_retained_samples':sum(s['rss_bytes']==0 for s in retained)})
summary=[]
for label in ['candidate1-fused-valid','candidate2']:
 for mode in ['cold','warm-rebuild','clean-rebuild']:
  for v in ['baseline','candidate']:
   selected=[x for x in records if x['series']==label and x['scenario']==mode and x['variant']==v];values=[x['last_positive_after_gc_bytes'] for x in selected if x['last_positive_after_gc_bytes'] is not None]
   summary.append({'series':label,'scenario':mode,'variant':v,'samples':len(values),'last_positive_after_gc_median_bytes':statistics.median(values) if values else None,'range_bytes':[min(values),max(values)] if values else None})
(R/'rss-derived.json').write_text(json.dumps({'method':'Last positive retained-stage RSS sample per process; terminal zeros unavailable, raw records unchanged. RSS includes the whole process and OS effects; not an Index-only metric.','records':records,'summary':summary})+'\n')
print('RSS summary derived without overwriting raw samples')
