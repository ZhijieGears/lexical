import sys, bz2, random
random.seed(13)
lines=[]
for l in bz2.open(sys.argv[1],'rt',encoding='utf-8',newline=''):
    parts=l.rstrip('\n').split('\t')
    if len(parts)==3: lines.append(parts[2].replace('\r',' '))
extra=['すもももももももものうち','東京都に住む。','  前後に空白  ','全角　空白','タブ\tと改行なし','〜～−－‖∥¢£¬','ｶﾀｶﾅとﾊﾝｶｸ','ＡＢＣ１２３とabc123','αβγとабв','𠮷野家で食べた','2026年12月5日（土）','iPhone15を買った','ーーー','ヴァイオリン','、。・「」','一二三四五六七八九十百千万億兆','かなカナ漢字ABC123!?','',' ','　','ｱｲｳｴｵ','㍻㌔','Ⅻ①⑩','😀絵文字','ア゙イ゚','中国語と日本語、그리고한국어']
lines+=extra
base=len(lines)-len(extra)
for _ in range(5000):
    a,b=random.sample(lines[:base],2)
    lines.append(a[:random.randint(0,len(a))]+random.choice(['',' ','A1','３．１４％','ー','、','　'])+b[random.randint(0,len(b)):])
open(sys.argv[2],'w',encoding='utf-8',newline='').write('\n'.join(lines)+'\n')
print(len(lines))
