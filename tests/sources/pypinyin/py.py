import sys, json, pypinyin
from pypinyin import lazy_pinyin, Style
lines=open(sys.argv[1],encoding='utf-8').read().split('\n')[:-1]
with open('py-pinyin.txt','w',encoding='utf-8') as fh:
    for l in lines: fh.write(' '.join(lazy_pinyin(l, style=Style.TONE, errors='ignore'))+'\n')
print(pypinyin.__version__)
