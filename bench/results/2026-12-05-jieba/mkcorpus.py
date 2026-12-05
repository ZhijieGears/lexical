import sys, bz2, random
random.seed(11)
lines=[]
for l in bz2.open(sys.argv[1],'rt',encoding='utf-8'):
    parts=l.rstrip('\n').split('\t')
    if len(parts)==3: lines.append(parts[2].replace('\r',' '))
extra=['我来到北京清华大学','他来到了网易杭研大厦','小明硕士毕业于中国科学院计算所，后在日本京都大学深造',
 'iPhone 15 Pro售价7999元，涨幅3.5%','C++和C#都是编程语言，AT&T是公司','2026年12月4日 星期五\r\n下午3点','　全角空格　与\t制表符',
 '……“你好”，他说。','ｉＰｈｏｎｅ１５','网址是www.example.com_v2，邮箱a-b@c.d','abc123def 4.5.6 .5 50%off','𠀀𠀁中文𪚥','\x1c分隔\x1f','',' ','龘龘龘龘龘龘']
lines+=extra
for _ in range(3000):
    a,b=random.sample(lines[:-len(extra)],2)
    lines.append(a[:random.randint(0,len(a))]+random.choice(['',' ','A1','3.14%','-','#'])+b[random.randint(0,len(b)):])
open(sys.argv[2],'w',encoding='utf-8').write('\n'.join(lines)+'\n')
print(len(lines))
