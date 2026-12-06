import json, opencc, sys
specs = [
 ("s2t", ["鼠标里面的硅是计算机的内存，头发发展。", "干燥的天干地支，乾坤", "后来的皇后", "一只手表", "汉字⿰氵青与𠀀", "⿰金门与门"]),
 ("t2s", ["鼠標裡面的矽是計算機的記憶體。", "乾坤 著作 嵼", "Hello, 世界！"]),
 ("s2tw", ["着重于台湾的户口", "里程碑"]),
 ("tw2s", ["著重於臺灣的戶口", "裏程碑"]),
 ("s2twp", ["鼠标和打印机连上了网络", "软件与硬件", "出租车"]),
 ("tw2sp", ["滑鼠和印表機連上了網路", "軟體與硬體", "計程車"]),
 ("s2hk", ["着重于台湾的户口", "群众路线"]),
 ("hk2s", ["著重於台灣的戶口", "羣衆路線"]),
 ("s2hkp", ["鼠标和打印机", "出租车与公交车"]),
 ("hk2sp", ["滑鼠和打印機", "的士"]),
 ("t2tw", ["裏面的僞造", "着重"]),
 ("tw2t", ["裡面的偽造", "著重"]),
 ("t2hk", ["裏面的僞造", "羣衆"]),
 ("hk2t", ["裏面的偽造", "群眾"]),
 ("t2jp", ["舊字體的藝術與傳說", "國語辭典"]),
 ("jp2t", ["旧字体の芸術と伝説", "国語辞典"]),
]
cases=[]
for conv, texts in specs:
    c=opencc.OpenCC(conv+'.json')
    for t in texts:
        cases.append({"params":{"conversion":conv},"value":t,"text":c.convert(t)})
safe=opencc.OpenCC('t2s.json', include_tofu_risk_dictionaries=False)
for t in ["乾坤 著作 嵼", "韛與䀹"]:
    cases.append({"params":{"conversion":"t2s","font_safe":True},"value":t,"text":safe.convert(t)})
json.dump({"operation":"convertChinese","note":"Expected texts come from the opencc 1.4.2 Python package (OpenCC 1.4.2), with include_tofu_risk_dictionaries=False for font_safe.","cases":cases}, open(sys.argv[1],'w'), ensure_ascii=False, indent=1)
for c in cases: print(c["params"], c["value"], "->", c["text"])
