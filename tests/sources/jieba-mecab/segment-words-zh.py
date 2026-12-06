import sys, bz2, random, json, jieba, jieba.posseg as pseg, logging
jieba.setLogLevel(logging.WARNING)
random.seed(5)
tat=[]
for l in bz2.open(sys.argv[1],'rt',encoding='utf-8',newline=''):
    p=l.rstrip('\n').split('\t')
    if len(p)==3: tat.append(p[2])
hand=['我来到北京清华大学','他来到了网易杭研大厦','小明硕士毕业于中国科学院计算所，后在日本京都大学深造',
 '工信处女干事每月经过下属科室都要亲口交代24口交换机等技术性器件的安装工作',
 'iPhone 15 Pro售价7999元，涨幅3.5%','C++和C#都是编程语言，AT&T是公司','2026年12月4日 星期五\r\n下午3点',
 '　全角空格　与\t制表符','……“你好”，他说。','ｉＰｈｏｎｅ１５','网址是www.example.com_v2，邮箱a-b@c.d',
 'abc123def 4.5.6 .5 50%off','𠀀𠀁中文𪚥','\x1c分隔\x1f','',' ','龘龘龘龘龘龘','結婚的和尚未結婚的','李小福是创新办主任也是云计算方面的专家',
 '永和服装饰品有限公司','我们中出了一个叛徒','韩冰冰喜欢吃冰棍儿','王二麻子去了长春市南关区','1.5倍速播放','这是一个伸手不见五指的黑夜']
cases=[]
for v in hand+random.sample(tat,150):
    cases.append({'params':{'language':'zh'},'value':v,'words':[{'text':w} for w in jieba.cut(v)]})
for v in hand+random.sample(tat,60):
    cases.append({'params':{'language':'zh','part_of_speech':True},'value':v,'words':[{'text':w,'tag':t} for w,t in pseg.cut(v)]})
for lang,v in [('zh-Hant-TW','我們中出了一個叛徒'),('zh-yue','佢哋聽日去香港'),('cmn-Hans-CN','我爱北京天安门')]:
    cases.append({'params':{'language':lang},'value':v,'words':[{'text':w} for w in jieba.cut(v)]})
for lang in ['en','fr','und','x-invalid-']:
    cases.append({'params':{'language':lang},'value':'Hello, world','reason':'unsupported-language'})
out={'operation':'segmentWords','note':'Expected words are what jieba 0.42.1 (jieba.cut, and jieba.posseg.cut with part_of_speech) gives. Hand cases, and Chinese sentences from Tatoeba (https://tatoeba.org), licensed under CC BY 2.0 FR (https://creativecommons.org/licenses/by/2.0/fr/).','cases':cases}
open(sys.argv[2],'w',encoding='utf-8').write(json.dumps(out,ensure_ascii=False,indent=1)+'\n')
print(len(cases))
