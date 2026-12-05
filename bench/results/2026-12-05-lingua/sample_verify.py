import sys, bz2, os, random
random.seed(29)
d=sys.argv[1]; out=[]
for f in sorted(os.listdir(d)):
    code=f.split('.')[0]
    rows=[l.rstrip('\n').split('\t') for l in bz2.open(os.path.join(d,f),'rt',encoding='utf-8',newline='')]
    rows=[r[2].replace('\t',' ').replace('\r',' ') for r in rows if len(r)==3 and r[2].strip()]
    if len(rows)<50: print('skip',code,len(rows)); continue
    for s in random.sample(rows,min(1500,len(rows))): out.append(code+'\t'+s)
open(sys.argv[2],'w',encoding='utf-8').write('\n'.join(out)+'\n')
print(len(out))
