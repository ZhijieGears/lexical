# Turns the ICU4J orders of collation-jobs.py into the cases of collation-rules.json and sort-settings.json.
import json
jobs=json.load(open('jobs.json'))
orders=open('orders.txt').read().split('\n')[:-1]
rules=jobs['rules']; tags=jobs['tags']
assert len(orders)==len(rules)+len(tags)
rc=[{"rules":r,"value":s,"error":o[6:]} if o.startswith('error') else {"rules":r,"value":s,"order":[int(x) for x in o.split(',')]} for (r,s),o in zip(rules,orders[:len(rules)])]
def params(t):
    tag,_,strength=t.partition('#')
    p={"language":tag}
    if strength: p["strength"]=strength
    return p
tc=[{"params":params(t),"value":s,"order":[int(x) for x in o.split(',')]} for (t,s),o in zip(tags,orders[len(rules):]) if not o.startswith('error')]
for (t,s),o in zip(tags,orders[len(rules):]):
    if o.startswith('error'): print('tag error',t,o[:100])
W=''
for name,cases in (('collation-rules.json',rc),('sort-settings.json',tc)):
    d=json.load(open(W+name)); d['cases']=cases
    open(W+name,'w').write(json.dumps(d,indent=1,ensure_ascii=False)+'\n')
print(len(rc),len(tc))
