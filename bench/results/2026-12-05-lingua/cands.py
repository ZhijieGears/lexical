import sys, bz2, os, random
m=dict(x.split(':') for x in "af:afr sq:sqi ar:ara hy:hye az:aze eu:eus be:bel bn:ben nb:nob bs:bos bg:bul ca:cat zh:cmn hr:hrv cs:ces da:dan nl:nld en:eng eo:epo et:est fi:fin fr:fra lg:lug ka:kat de:deu el:ell gu:guj he:heb hi:hin hu:hun is:isl id:ind ga:gle it:ita ja:jpn kk:kaz ko:kor la:lat lv:lvs lt:lit mk:mkd ms:zsm mi:mri mr:mar mn:khk nn:nno fa:pes pl:pol pt:por pa:pan ro:ron ru:rus sr:srp sn:sna sk:slk sl:slv so:som st:sot es:spa sw:swh sv:swe tl:tgl ta:tam te:tel th:tha ts:tso tn:tsn tr:tur uk:ukr ur:urd vi:vie cy:cym xh:xho yo:yor zu:zul".split())
random.seed(5); d=sys.argv[1]; out=open(sys.argv[2],'w',encoding='utf-8')
for code,t in sorted(m.items()):
    f=os.path.join(d,t+'.tsv.bz2')
    if not os.path.exists(f): print('missing',code); continue
    rows=[l.rstrip('\n').split('\t') for l in bz2.open(f,'rt',encoding='utf-8',newline='')]
    rows=[r[2] for r in rows if len(r)==3 and 10<=len(r[2])<=200 and '\t' not in r[2] and '\r' not in r[2]]
    random.shuffle(rows)
    for s in rows[:40]: out.write(code+'\t'+s+'\n')
