import sys, fugashi, ipadic
# The ipadic Python package's unk.def tags unknown symbols 記号,一般; mecab-ipadic 2.7.0-20070801 has 名詞,サ変接続
# with the same ids and cost, so only the tag changes.
t=fugashi.GenericTagger(ipadic.MECAB_ARGS)
SYMBOL=3
def tag(w):
    if w.is_unk and w.char_type==SYMBOL: return '名詞-サ変接続'
    return '-'.join(x for x in w.feature[:4] if x!='*')
def words(l): return [(w.surface, tag(w)) for w in t(l)]
if __name__=='__main__':
    lines=open(sys.argv[1],encoding='utf-8',newline='').read().split('\n')[:-1]
    with open(sys.argv[2],'w',encoding='utf-8',newline='') as o:
        for l in lines:
            o.write('\x01'.join(s+'\x02'+g for s,g in words(l))+'\n')
