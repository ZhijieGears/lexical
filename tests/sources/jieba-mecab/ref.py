import sys, jieba, jieba.posseg as pseg, logging
jieba.setLogLevel(logging.WARNING)
lines=open(sys.argv[1],encoding='utf-8',newline='').read().split('\n')[:-1]
with open(sys.argv[2],'w',encoding='utf-8',newline='') as a, open(sys.argv[3],'w',encoding='utf-8',newline='') as b:
    for l in lines:
        a.write('\x01'.join(jieba.cut(l)).replace('\n','\\n')+'\n')
        b.write('\x01'.join(w+'\x02'+t for w,t in pseg.cut(l)).replace('\n','\\n')+'\n')
print(jieba.__version__)
