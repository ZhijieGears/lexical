import sys, time, collections, fasttext
m = fasttext.load_model(sys.argv[2])
norm = {'cmn':'zh','pes':'fa','zsm':'ms','lvs':'lv','swh':'sw','khk':'mn','kmr':'ku','yid':'yi'}
rows=[l.rstrip('\n').split('\t',1) for l in open(sys.argv[1],encoding='utf-8')]
out=open(sys.argv[3],'w',encoding='utf-8')
t=time.perf_counter()
for code,text in rows:
    labels,probs=m.predict(text,k=1)
    out.write('%s\t%s\t%.6f\n'%(code,labels[0][9:],probs[0]))
print('%.1f us/text'%((time.perf_counter()-t)/len(rows)*1e6))
