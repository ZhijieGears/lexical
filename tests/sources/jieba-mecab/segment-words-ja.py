import sys, bz2, random, json
sys.path.insert(0, sys.argv[3])
import ref_ja
random.seed(7)
tat=[]
for l in bz2.open(sys.argv[1],'rt',encoding='utf-8',newline=''):
    p=l.rstrip('\n').split('\t')
    if len(p)==3: tat.append(p[2])
hand=['すもももももももものうち','東京都に住む。','  前後に空白  ','全角　空白','〜～−－‖∥¢£¬','ｶﾀｶﾅとﾊﾝｶｸ','ＡＢＣ１２３とabc123',
 'αβγとабв','𠮷野家で食べた','2026年12月5日（土）','iPhone15を買った','ヴァイオリン','一二三四五六七八九十百千万億兆','かなカナ漢字ABC123!?',
 '','　','ｱｲｳｴｵ','😀絵文字','0.3のシャー芯','メール/ニュース','「ちょっとカタいかな～」','かなり多くの人々が今なおそれを信じている。',
 '外国人参政権','この先生きのこるには','ーーーー','あああああああああああああああああああああああああああああ']
f=json.load(open(sys.argv[2],encoding='utf-8'))
cases=f['cases']
for v in hand+random.sample(tat,150):
    cases.append({'params':{'language':'ja'},'value':v,'words':[{'text':s} for s,_ in ref_ja.words(v)]})
for v in hand+random.sample(tat,60):
    cases.append({'params':{'language':'ja','part_of_speech':True},'value':v,'words':[{'text':s,'tag':g} for s,g in ref_ja.words(v)]})
cases.append({'params':{'language':'ja-JP'},'value':'日本語の文','words':[{'text':s} for s,_ in ref_ja.words('日本語の文')]})
f['note']=('Chinese: expected words are what jieba 0.42.1 (jieba.cut, and jieba.posseg.cut with part_of_speech) gives. '
 'Japanese: what MeCab 0.996 (fugashi 1.5.2) gives with mecab-ipadic 2.7.0-20070801 (the ipadic 1.0.0 Python package, '
 'whose unk.def tags unknown symbols 記号-一般 where the published source has 名詞-サ変接続; the cases follow the source). '
 'Hand cases, and Chinese and Japanese sentences from Tatoeba (https://tatoeba.org), licensed under CC BY 2.0 FR '
 '(https://creativecommons.org/licenses/by/2.0/fr/).')
open(sys.argv[2],'w',encoding='utf-8').write(json.dumps(f,ensure_ascii=False,indent=1)+'\n')
print(len(cases))
