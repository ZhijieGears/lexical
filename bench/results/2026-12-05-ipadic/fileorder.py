# Recovers the order mecab-dict-index of MeCab 0.996 read the mecab-ipadic word lists in from a compiled sys.dic: within one
# surface the tokens keep that order; a token is matched to its line by ids, cost and features. argv: the source directory (EUC-JP *.csv) and the dump of dumpdic.py.
import os, sys, subprocess, collections, graphlib
D=sys.argv[1]
files=sorted(f for f in os.listdir(D) if f.endswith('.csv'))
byfeat=collections.defaultdict(list)
for f in files:
    txt=subprocess.run(['iconv','-f','euc-jp','-t','utf-8',os.path.join(D,f)],capture_output=True,check=True).stdout.decode()
    for i,l in enumerate(txt.splitlines()):
        p=l.split(',',4)
        byfeat[(p[1],p[2],p[3],p[4])].append((p[0],f))
pairs=collections.Counter()
prev=None
for l in open(sys.argv[2],encoding='utf-8'):
    t=l.rstrip('\n').split(' ',4)
    c=byfeat[(t[1],t[2],t[3],t[4])]
    if len(c)==1:
        cur=c[0]
        if prev and prev[0]==cur[0] and prev[1]!=cur[1]:
            pairs[(prev[1],cur[1])]+=1
        prev=cur
    else:
        prev=None
for (a,b) in pairs:
    if (b,a) in pairs: print('conflict',a,b)
g=graphlib.TopologicalSorter()
for (a,b) in pairs: g.add(b,a)
print(list(g.static_order()))
