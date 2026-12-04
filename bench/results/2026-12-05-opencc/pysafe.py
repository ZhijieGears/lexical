import sys, opencc
lines=open(sys.argv[1],encoding='utf-8').read().split('\n')[:-1]
for c in sys.argv[2:]:
    cv=opencc.OpenCC(c+'.json', include_tofu_risk_dictionaries=False)
    with open('pysafe-'+c+'.txt','w',encoding='utf-8') as fh:
        for l in lines: fh.write(cv.convert(l)+'\n')
