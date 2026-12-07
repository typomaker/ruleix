"""Exact rank permutation counts using integer dynamic programming."""
import argparse,importlib.util,json,math
from pathlib import Path

def rank_pvalue(before,after):
 values=before+after;n=len(before)
 ranks=[2+2*sum(v<x for v in values)+sum(v==x for v in values)-1 for x in values]
 center=n*(len(values)+1);observed=abs(sum(ranks[:n])-center)
 if observed==0:return 1.0
 ways=[{} for _ in range(n+1)];ways[0][0]=1
 for used,rank in enumerate(ranks):
  for count in range(min(n,used+1),0,-1):
   for subtotal,total in ways[count-1].items():
    joined=subtotal+rank;ways[count][joined]=ways[count].get(joined,0)+total
 denominator=math.comb(len(values),n);assert sum(ways[n].values())==denominator
 return sum(total for subtotal,total in ways[n].items() if abs(subtotal-center)>=observed)/denominator

def validate(target):
 spec=importlib.util.spec_from_file_location('reference','docs/experiments/cardinality-work/significance.py');reference=importlib.util.module_from_spec(spec);spec.loader.exec_module(reference)
 cases=[([1,2,3],[4,5,6]),([1,1,1],[1,1,1]),([0,0,1],[0,1,1]),([1,8,2,9,3,7],[4,6,5,2,1,8]),([100,101,103,101,105,99],[101,103,100,102,105,100])]
 results=[]
 for a,b in cases:
  old=reference.rank_pvalue(a,b);new=rank_pvalue(a,b);assert old==new,(a,b,old,new)
  results.append({'baseline':a,'candidate':b,'enumeration':old,'dynamic_programming':new})
 Path(target).write_text(json.dumps({'method':'Same index-subset permutation distribution as the original exhaustive rank test; doubled integer ranks preserve ties exactly. Each DP count selects distinct sample positions, including equal-valued positions.','validation':results},indent=2)+'\n')

def summarize(directory):
 results=[]
 for p in Path(directory).glob('run-summary*.json'):
  for row in json.loads(p.read_text()):
   if row['unit'] not in ['ns/op','p99-ns/request','p99.9-ns/request']:continue
   a,b=row['samples']['baseline'],row['samples']['candidate'];pv=rank_pvalue(a,b);state='not resolved'
   if min(len(a),len(b))<6:state='insufficient samples'
   elif pv<.05 and row['delta_percent']:state='slower' if row['delta_percent']>0 else 'faster'
   result={'benchmark':row['benchmark'],'unit':row['unit'],'delta_percent':row['delta_percent'],'p_two_sided':pv,'state':state,'samples_per_variant':[len(a),len(b)]};results.append(result);print(json.dumps(result),flush=True)
 (Path(directory)/'run-latency-significance.json').write_text(json.dumps(results,indent=2)+'\n')
if __name__=='__main__':
 parser=argparse.ArgumentParser();parser.add_argument('directory');args=parser.parse_args();summarize(args.directory)
