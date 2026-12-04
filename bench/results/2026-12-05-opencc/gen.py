import sys, glob, random, os
random.seed(7)
d=sys.argv[1]
keys=[]
for f in sorted(glob.glob(os.path.join(d,'*.txt'))):
    for l in open(f,encoding='utf-8'):
        if l.startswith('#') or not l.strip(): continue
        k,v=l.rstrip('\r\n').split('\t',1)
        keys.append(k); keys.extend(v.split(' '))
lines=list(dict.fromkeys(keys))
extra=['，','。',' ','A','1','⿰氵青','⿱艹⿰日月','⿰']
pool=keys+extra
for _ in range(40000):
    n=random.randint(2,12)
    lines.append(''.join(random.choice(pool) for _ in range(n)))
with open('corpus.txt','w',encoding='utf-8') as fh:
    for l in lines: fh.write(l.replace('\n','')+'\n')
print(len(lines))
