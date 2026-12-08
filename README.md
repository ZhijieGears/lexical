# lexical

按语言与文字处理文本，只用词典与规则，不用模型。每个操作收一批值（最多 1000 个）：转换值的操作按顺序给出每个值的结果，排序给出排好的下标；错误只用于整个请求无法处理的情况。

- 契约：[`contract/openapi.yaml`](contract/openapi.yaml)；清单：[`gear.yaml`](gear.yaml)。
- 各语言的实现都要通过的用例：`tests/cases/`。
- 用例的期望值从 `tests/sources/` 来，`tests/make`（`go run ./tests/make tests`）把其中每一条原样写成用例（`TestGeneratedCasesAreCurrent` 核对），用例测试逐条与实现比，参照的每个输出都要与实现一致。别的运行时的参照只存输出，文件顶层的 `reference` 写明参照、版本、运行时与调用方式；导出 ICU、OpenCC、jieba 与 MeCab 输出的脚本不提交，见提交 2c43a8a 的 `tests/sources/`，排序的另几个见提交 d116e0e 与 f71d83c 的 `tests/sources/icu/`（ICU4J 78.3 的两份在 f71d83c，日期加上 dz 的也在 f71d83c）（同样的版本下重现，CPython 3.14.4、Node.js 24.21.0 与 OpenJDK 25）：
  - `icu/normalize-date.json`：ICU 78.3（Node.js 24.21.0，CLDR 48.0）的 Intl.DateTimeFormat 在 46 个语言区域写出的日期。
  - `icu/sort-texts.json`：ICU 78.3（Node.js 24.21.0）的 Intl.Collator 给出的顺序。
  - `icu/sort-tailorings.json`：同上，数据包里 ICU 也有数据的 121 种排序规则各排一次规则里写到的字符串；中文的拼音、笔画、注音按 CLDR 的完整规则建，ICU 用的是简短版，只留两者顺序一致的字符串。
  - `icu/sort-settings.json`：ICU4J 78.3（OpenJDK 25）的 Collator.getInstance 给出的顺序：Intl.Collator 不认的 `-u-` 键（kb、kc、kr、kv、ka）、带强度的 kc、各种写法的语言标记、大数字的数字排序、未分配码位与汉字的隐式权重、不连续的缩约。
  - `icu/collation-rules.json`：ICU4J 78.3 的 RuleBasedCollator 按规则字符串（CLDR 的规则没用到的写法与重置位置，外加 850 条随机生成的规则）给出的顺序或拒绝的原因，`ops` 的 `TestRulesOrderAsICU` 在发布的根排序上逐条比。
  - `opencc/convert-chinese.json`：OpenCC 1.4.2（Python 包，CPython 3.14.4）16 种转换与 font_safe 的结果。
  - `jieba/segment-words.json`：jieba 0.42.1（CPython 3.14.4）的 jieba.cut 与 jieba.posseg.cut。
  - `mecab/segment-words.json`：MeCab 0.996（fugashi 1.5.2，mecab-ipadic 2.7.0-20070801）的分词与词性；未知的符号照源文件的 unk.def 标 名詞-サ変接続。
  - `lingua-go/detect-language.json`、`pypinyin/to-pinyin.json`：lingua-go 1.4.0（照 `lingua-go.patch` 改过）与 pypinyin 0.55.0 对照过的结果。
  - `own/`：照标准与契约手写的用例（日期的 ISO 写法，分词不支持的语言）。
- Go：`github.com/ZhijieGears/lexical`；`lexical.New(数据目录, 配置)` 实现生成的 `gen.Handler`，`Open`、`Handler`、`Manifest` 与 `New` 的签名与每个 Gear 一样，launchpad 在进程内直接调，远程调用用 `gen.Client`，签名相同。
- 单独运行：`gear-lexical serve --data DIR --socket PATH` 或 `--port N`；`DIR` 里放数据包 `<名字>.gpk`，缺的包只影响用它的操作（返回 `gear.data_missing`）；`--config FILE` 的 `lazy` 列出第一次用到时才加载的单位（默认都在启动时加载）：`opencc`、`pinyin`、`collation`、`dates`、`jieba-lang-zh`、`ipadic-lang-ja` 各是一个，装上的 `lingua-lang-*` 合成一个 `lingua`，代码里建的表是 `normalize`、`charset-gb18030`、`charset-cjk`、`charset-singlebyte`、`romanize`、`langid`；`/healthz`、`/manifest` 与 `Gear-Timeout` 头来自 [gearkit](https://github.com/ZhijieGears/gearkit)。

功能目录分给这个 Gear 的功能：

- 分词与词性（按语言；中文、日文、泰文这类不以空格分词的语言要专门分词）
- 文字转写：繁简转换、拼音（多音字）、日文假名与罗马字、各文字的拉丁转写
- 错别字纠正
- 语种识别
- 自由文本的规范化：全半角、数字与日期的写法、空白（单个值的规范化在 D1，整列在 C7）
- 词法查询改写：同义词、转写、纠错
- 按语言排序：Unicode 排序算法与各语言的规则（例如中文的拼音与笔画）
- 字符集转换与私用区码位映射（GB 18030、Big5、Shift_JIS……）

操作：

- `normalizeText`：自由文本的规范化，依次做全角与半角、数字、空白，最后是 Unicode 规范形式（默认 NFC）。全角与半角默认只换字母、数字与半角的片假名、谚文、符号，全角标点不动；`width: all` 照 UAX #11 全部折叠。数字把各文字的十进制数字（Nd）换成 ASCII，①、²、汉字数字不动。空白把各种换行统一成 LF、别的空白合成一个空格、去掉行首行尾与多余的空行，并去掉软连字符与零宽空格这几个不可见字符；零宽连接符 U+200D 与零宽不连接符 U+200C 要用来组成表情与波斯文这类文字，不去掉。各步都能关掉。
- `decodeText`、`encodeText`：在 UTF-8 与旧的字符编码之间转换，照 WHATWG Encoding Standard 的解码器与编码器（与浏览器相同）：GB 18030 与 GBK、Big5（含 HKSCS）、EUC-KR、Shift_JIS、EUC-JP、ISO-2022-JP、UTF-16 与 27 种单字节编码。GB 18030 按 2022 版解码。解不了的字节序列成为 U+FFFD，编不了的字写成 `?`，结果里给出个数。
- `mapPrivateUse`：把旧的转换程序放进私用区、现在已有标准码位的字换成标准码位；现在有 `gb18030` 一张表（GBK 与 GB 18030-2000、-2005 的 106 个字）。
- `convertChinese`：繁简转换，照 OpenCC 1.4.2 的 16 种转换（`s2t`、`t2s`、`s2twp` 等），读数据包 `opencc`；`font_safe` 在转成简体时不写出常用字体里没有的字，默认关，与 OpenCC 的默认一样，结果与 OpenCC 一致。
- `toPinyin`：汉字转汉语拼音，读数据包 `pinyin`；多音字按所在的词定读音，结果同时给出每个字的全部读音。`style` 是声调符号（默认）、数字（轻声写 5）、不带声调或首字母；ü 在各种写法里都写 ü。
- `romanize`：把假名、谚文与西里尔字母写成拉丁字母，每种文字照一种公布的标准，由参数选：`japanese` 是修正黑本式（默认，照 BGN/PCGN）、训令式或日本式（1954 年内阁告示第 1 号），`korean` 是韩国的罗马字标记法（默认）或它的逐字母转写，`cyrillic` 是 ISO 9:1995（默认）或俄语的 BGN/PCGN 1947。别的字原样留着：汉语拼音用 `toPinyin`，汉字转假名要分词的读音词典。不查词典的限制：日文分不出词与汉字的边界（助词 は へ 写成 ha he），韩文不写合成词插入的 ㄴ 这类要词典的音变。假名与谚文写成小写，西里尔字母保留大小写。
- `convertKana`：平假名与片假名互换，按 Unicode 一一对应；ー 与半角片假名不动（半角用 `normalizeText`）。
- `normalizeDate`：按语言把写出来的日期读成 ISO 8601（`2026年12月4日`、`4 de diciembre de 2026`、`12/4/26` 都成为 `2026-12-04`；只有年月时 `2026-12`），读数据包 `dates`（CLDR 48 的月名、星期名、各地区数字日期的年月日顺序与序数后缀）；读不了的给出原因：不是日期、没有年份、日期不存在。月名与星期名不带重音也认（decembre），只要去掉重音后在那个语言里仍只对应一个名字。两位年份按参照日（默认今天）照 ICU 的规则取。只读公历：别的历法的年份、时刻与“明天”这类相对的说法归日历的功能，不在这里。
- `segmentWords`：分词，可带词性，读数据包 `jieba-lang-zh`。中文（zh 与 cmn，不分简繁与地区；粤语 yue 不算）照 jieba 0.42.1 切：词典里概率最大的切法，词典外连着的单字由它的隐马尔可夫模型定，结果与 jieba 的 Python 包逐词一致；值里的每个字（含空白与标点）都在一个词里。`part_of_speech` 给出 jieba 的词性标记（n、v、nr、ns、m、eng、x 等），这时照 `jieba.posseg` 切，`%` 与 `-` 不并进字母数字块，有几处与不带词性时不同。日文（ja）照 MeCab 0.996 用 mecab-ipadic 2.7.0-20070801 切（数据包 `ipadic-lang-ja`），结果与 MeCab 逐词一致；词之间的空白不算词（与 MeCab 相同）；词性是 IPAdic 的前四个特征（名詞-固有名詞-地域-一般）。还不切的语言给出原因 `unsupported-language`。
- `detectLanguage`：判断每个值是哪种语言，给出 ISO 639-1 代码（nb 是书面挪威语，nn 是新挪威语），读装上的数据包 `lingua-lang-<语言>`。照 lingua-go 1.4.0 的高精度模式在它的 75 种语言里判断：先按文字与少数语言才用的字母定，再比各语言的字母一到四元组的概率；只看字母，数字、标点与符号不算。`languages` 只在给出的语言里判断（至少两种），不给时在装上的全部语言里判断；给出没装的语言时返回 `gear.data_missing`。没有字母、或两种语言一样可能时给出原因 `undetermined`。一两个词的短值常常判错：Tatoeba 上 20 个字以下的句子约六成判对，更长的约八成，两者都支持的 54 种语言里约九成（`bench/results/2026-12-05-lingua/accuracy.txt`）。
- `sortTexts`：按一种语言的规则排序，给出排好的下标；读数据包 `collation`。照 ICU 78 的做法实现 Unicode 排序算法：根排序是 CLDR 48 的 FractionalUCA.txt（Unicode 17），各语言的规则是 CLDR 48 的排序规则，在一种语言第一次用到时建成表，结果与 ICU 78.3 一致。中文默认按拼音（汉字排在拉丁字母之前），`zh-u-co-stroke` 与繁体按笔画，另有注音、部首（`unihan`）、西班牙语传统、德语电话簿、表情（`und-u-co-emoji`）等排序；`-u-` 里可设 `ka`、`kb`、`kc`、`kf`、`kn`、`kr`、`kv`，强度由请求定。CLDR 标为 unconfirmed 与 provisional 的规则不用（与 ICU 相同）。

每个功能做到了哪一步、依据哪些标准与法规、比过哪些候选、选了哪个：[`candidates.yaml`](candidates.yaml)。

## 数据包

照 launchpad docs/platform/gears.md 第 3.3 节：8 MB 以内的表是一个包，按包里的索引就地查——`dates` 按语言区域、`collation` 按规则集，第一次用到时才读出、建好；超过 8 MB 的表按语言拆成 `<表>-lang-<语言>`，只装要用的语言：`jieba-lang-zh`、`ipadic-lang-ja` 与 75 个 `lingua-lang-<语言>`。各表的包都在 Release `data/<表>/<版本>` 里，`gear.yaml` 的 `data:` 列出每个包。

| 表 | 内容 | 许可与署名 | 怎样更新 |
| --- | --- | --- | --- |
| `dates` | CLDR 48（cldr-json 48.0.0）766 个语言区域的公历月名、星期名、纪元、日期格式与 RBNF 的数字序数后缀，每个区域一行，按区域名索引（cldr-json 的区域都已展开，不需要别的区域的）；包 165.7 KB | Unicode License v3；署名同上 | 改 `data/dates.go` 的 `cldrJSONVersion`，再 `fetch`、`build`，同上；用新版 Node.js 跑提交 2c43a8a 的 `tests/sources/icu/normalize-date.js` 重新写出 ICU 的那部分（`tests/sources/icu/normalize-date.json`，头部 `reference` 跟着改），再 `go run ./tests/make tests` |
| `opencc` | OpenCC 的码表与转换配置，加上它的构建生成的五张表 | Apache-2.0；署名写在 `gear.yaml` 的 `data:`、包的元数据与 Release 说明里 | 改 `data/opencc.go` 的 `openccTag`，`go run ./data/build fetch opencc data/opencc/sources`，再 `build`，用 `list` 把版本、大小与 sha256 写进 `gear.yaml`，跑测试 |
| `pinyin` | pinyin-data 的单字读音与 phrase-pinyin-data 的词的读音 | MIT 与 Unicode License v3（单字读音出自 Unihan）；署名同上 | 改 `data/pinyin.go` 的两个版本标签，再 `fetch`、`build`，同上 |
| `jieba` | jieba 0.42.1 的词典 dict.txt（34.9 万词，词频与词性）与 finalseg、posseg 的概率表（Python 字面量读成行） | MIT；署名同上 | 改 `data/jieba.go` 的 `jiebaTag`，再 `fetch`、`build`，同上；照 `bench/results/2026-12-05-jieba/` 的脚本用新版 jieba 重新对照，用提交 2c43a8a 的 `tests/sources/jieba-mecab/` 的程序重新写出参照的输出（存进 `tests/sources/jieba/`，头部 `reference` 跟着改），再 `go run ./tests/make tests` |
| `ipadic` | mecab-ipadic 2.7.0-20070801 的词表（39.2 万词，含读音等全部特征）、连接代价、字类与未知词，从 EUC-JP 按 JIS X 0208 的对应读成 UTF-8 | IPADIC 许可（NAIST 与 ICOT，允许再分发，须附它的 NO WARRANTY 一节：包里带着 COPYING 全文）；署名同上 | 新版的源文件改 `data/mecab.go` 的 `ipadicVersion`，再 `fetch`、`build`，同上；词表的读入顺序 `ipadicFileOrder` 照 `bench/results/2026-12-05-ipadic/fileorder.py` 从参照的 sys.dic 重新读出，再用那里的脚本重新对照，用提交 2c43a8a 的 `tests/sources/jieba-mecab/` 的程序重新写出参照的输出（存进 `tests/sources/mecab/`，头部 `reference` 跟着改），再 `go run ./tests/make tests` |
| `lingua` | lingua-go v1.4.0 的 75 种语言的字母一到四元组模型，每种语言一个包（protocol buffer 读成行：它的概率表，再按字节序排好的 n 元组与概率的行号）；不收五元组。75 个包共 138.1 MB，装上的语言在加载时合成一个识别器（单位 `lingua`） | Apache-2.0（包里带着 LICENSE 全文）；署名同上 | 改 `data/lingua.go` 的 `linguaTag`，再 `fetch`、`build`，同上；用 `bench/results/2026-12-05-lingua/` 的程序与改过的新版 lingua-go 重新对照，照 `tests/sources/lingua-go/` 重新写出参照的输出，再 `go run ./tests/make tests` |
| `collation` | CLDR 48 的根排序表 FractionalUCA.txt、136 个语言的排序规则与排序的上级语言（supplementalData.xml）；按规则集索引；包 3.9 MB | Unicode License v3；署名同上 | 改 `data/collation.go` 的 `cldrTag`，按新版 `common/collation/` 改 `cldrCollationLocales`，再 `fetch`、`build`，同上；包建好时把每种规则都建一遍，建不了的不出包。再照 `bench/results/2026-12-05-collation/` 的 `verify_test.go.txt` 与 `compare.js` 对照新版的 CollationTest 与 ICU |

## 跟随的上游

自己写的部分照下面的上游写；查到新版本时照上表的“怎样更新”换版本，重跑对照与用例。

- 排序与日期：CLDR 每年发布两次（https://cldr.unicode.org/index/process），collation 与 dates 的包带 `updates: P6M`，版本日期过了半年，健康检查就把它们列为可能过期；每次 CLDR 发布后对照一次，同时换用对照的 ICU 与 Node.js。
- 规范化与全角半角：Unicode 每年 9 月发布一版，UAX #11 与 NormalizationTest 随它变；随 golang.org/x/text 升到新的 Unicode 版本时一起对照。
- 字符集转换：WHATWG Encoding Standard 是活标准，GB 18030 按国家标准的修订；每年查一次 Encoding Standard 的变更记录。
- 繁简转换（OpenCC）、拼音（pinyin-data、phrase-pinyin-data）、分词（jieba、MeCab 与 mecab-ipadic）、语言识别（lingua-go）、转写的标准（修正黑本式、韩国罗马字标记法、ISO 9、BGN/PCGN）：都没有固定的发布周期，每年查一次有没有新版本。

## 性能目标

服务的需求：launchpad 在同一进程里调，用在表单与导入的文本、检索前的处理上，一次请求最多 1000 个值，要求与界面的一次往返相比可以忽略。

- 规范化：100 个字以内的值每个 5 µs 以内，每个值分配的内存不超过输入长度的 4 倍；
- 字符集转换：每 KiB 输入 20 µs 以内；
- 排序：1000 个短文本一次 2 ms 以内（单独量的部分“排序 1000 个值”）；
- 整个包的常驻内存（不含数据包）2 MiB 以内：代码里建的表全部建好约 1.2 MB，其中编码的码表是 `charset-*` 三个单位（charset-cjk 0.84 MB、charset-gb18030 0.23 MB、charset-singlebyte 0.08 MB），`romanize`、`langid`、`normalize` 合起来不到 0.05 MB（随语言与功能增多再定）。
- 数据包读入后的常驻内存按包另算，目标从包的大小定：不超过包文件的 2 倍；超过 2 倍说明多留了一份（例如包本身与建好的结构都留着）。读入后是加载后的堆（`bench/results/2026-12-07-a766ea8/` 的 load；第一次用到时才建的部分与进程峰值在 `bench/results/2026-12-07-memory/`）：
  - opencc：包 2.6 MB，读入后 3.7 MB（1.4 倍）。
  - pinyin：包 3.4 MB，读入后 3.3 MB（1.0 倍：键与值合进一块内存，读音用编号）。
  - collation：包 3.9 MB，读入后 1.9 MB（0.47 倍）；各语言的规则在第一次用到时才建：用过 11 个常用语言后 3.3 MB，再加中文的拼音与笔画 5.7 MB，151 种规则全部建过 9.1 MB（2.3 倍）。
  - dates：包 166 KB，读入后 0.01 MB；各语言区域在第一次用到时才建：用过 11 个常用语言后 0.05 MB，766 个区域全部建过 2.6 MB（16 倍）。
  - jieba-lang-zh：包 16.8 MB，读入后 14.9 MB（0.89 倍，词典是按字排的前缀树），分过 9.2 万行后不变（`bench/results/2026-12-05-jieba/memory.txt`，量的是内容相同、名为 jieba 的包）。
  - ipadic-lang-ja：包 57.8 MB（词的全部特征都在包里），读入后 23.4 MB（0.40 倍：内存里只留词性的编号），分过 25.4 万行后不变（`bench/results/2026-12-05-ipadic/memory.txt`，同上）。
  - lingua：75 个 `lingua-lang-*` 包共 138.1 MB，装上的语言在加载时合成一个单位 `lingua`，75 种全装时读入后 81 MB（0.59 倍：概率按值去重，n 元组放进按字的前缀树）；每个 `lingua-lang-*` 包自己只是映射，单独加载 0.12–0.20 ms、约 10 KB。合成时逐个包、逐行地边读边并进前缀树，不留整份中间副本，进程峰值约 0.42–0.43 GB，合完只留约 80 MB。
  - 2 倍的目标管读入后与常用的情况；collation 的规则全部建过、dates 的区域全部建过超过 2 倍，只记下、不算超出：那些表只在有人用到那种规则或区域时才建。
- 启动（`bench/results/2026-12-07-a766ea8/` 的 load）：全部单位都在启动时加载约 2.35 s（5 次 2.32–2.43 s），常驻 125 MB，进程峰值约 0.58 GB（`bench/results/2026-12-07-memory/`）；大头是 75 种语言的 `lingua`（1.75 s、81 MB），在 `lazy` 里列出它，就推迟到第一次 `detectLanguage` 时才读入；只装要用的语言，读入的也少。其余较重的是 ipadic-lang-ja（0.40 s、23.4 MB）、jieba-lang-zh（0.19 s、14.9 MB）、pinyin（0.046 s、3.3 MB）、collation（0.035 s、1.9 MB）与 opencc（0.032 s、3.7 MB）；dates 0.14 ms、0.01 MB，代码里建的表都不到 2 ms。

## 候选与选择

用 devkit 的 `gearbench` 量（用法与 `bench/` 的约定见 devkit 的 README），原始输出在 `bench/results/`。

- **规范化与字符集转换都用自己写的**：只有它通过全部用例（WHATWG 编码标准与 GB 18030-2022、UAX #11）；字符集转换两轮都比 golang.org/x/text 快 1.3–3.9 倍、比 mahonia 快 1.4–2.7 倍，全角与半角和 x/text 在波动之内。每个值 0.1–0.9 µs，在性能目标之内；全部编码都用过时常驻内存比基线多约 1.2 MiB。
- **Unicode 规范形式用 golang.org/x/text unicode/norm**：Go 的标准实现，通过 Unicode 17.0.0 的 NormalizationTest.txt 全部 20034 行，用例 8/8；连同 normalizeText 的其余几步每个值 0.71–0.79 µs、分配 703 B，程序多约 48 KB。
- **繁简转换用自己写的**：照 OpenCC 1.4.2 的做法，16 种转换与 OpenCC 1.4.2 逐字一致；两个 Go 库码表旧、缺转换，两轮都慢 1.45–1.9 倍，常驻内存多约 31 MB。每个值约 1.2 µs（第 1 轮 1.10–1.34、第 2 轮 1.17–1.35 µs；量时别的程序占了约 4.7–5.0 个核，差别都在波动之外）。
- **汉字转拼音用自己写的**：只有它按词定多音字（用例 13/13，go-pinyin 6/13）；每个值约 1.2 µs，go-pinyin 两轮都慢 2.3–2.6 倍（量时别的程序占了约 4.5–5.0 个核）。数据包 pinyin 读入后约 3.3 MB，go-pinyin 只带单字码表，约 1.2 MB。
- **排序用自己写的**：照 ICU 78 实现，CLDR 48 的 CollationTest 全部通过，126 种规则与 ICU 78.3 逐对一致（ICU 没有数据的 5 种除外）；golang.org/x/text collate 的规则是 CLDR 23，用例 42 个里错 19 个，留作比较对象。约 8 个值的列表两轮都比 x/text 快 1.4 倍（约 3.2 µs）；1000 个值一次 0.26 ms，在 2 ms 的目标之内，x/text 快约 7%（在波动的边上）但结果错（量时别的程序占了约 1.1–1.2 个核）。
- **假名、谚文与西里尔字母的转写用自己写的**：只有它照标准写长音、ん 与外来语的小假名（用例 41/41，四个 Go 库 0–12/41，都只有一种写法），只有它有谚文（Go 里唯一的库是 GPL-3.0）与俄语以外的西里尔字母（用例 42/42，iuliia-go 34/42、translit 31/42）。每个值：假名 0.83–0.92 µs，与 kana-tools 在波动之内，gojp/kana 两轮都慢约 1.2 倍，yosida95/romaji 快 1.3–1.5 倍但用例 0/41（护照式全大写），krconv 慢 22–25 倍；谚文 0.41–0.42 µs；西里尔 1.1–1.3 µs，translit 快 2.3–2.7 倍（它只查俄语的一张单字表，自己写的要先做 NFC、按带组合符号的多字键查 ISO 9 的全部字母，结果再做一次 NFC），iuliia-go 慢 1.5–1.8 倍；都在规范化每个值 5 µs 的量级之内。转写的表编在程序里，各库常驻内存 0.01–0.11 MB（量时别的程序占了约 4.2–4.3 个核）。
- **日期的写法用自己写的**：只有它照 CLDR 48 读全部用例（591/591；go-dateparser 557/591，把没有年份的 12/4 读成 2012-04、带时刻的值当成日期；dateparse 只认英文月名，141/591）。每个值约 1.6 µs（两轮 1.64、1.63 µs），go-dateparser 慢约 105 倍，dateparse 快 2.4 倍但只读英文与数字（量时别的程序占了约 0.1 个核；读数是在加上不带重音的名字之前、用 585 个用例量的）。数据包 dates 读入后 0.01 MB（用过 11 个常用语言后 0.05 MB），go-dateparser 的常驻内存约 4.2 MB。
- **中文分词与词性用自己写的**：只有它与 jieba 0.42.1 逐词一致（9.2 万行对照，用例 177/177、85/85）。分词每句约 5.7 µs，gojieba 快约 1.2 倍但要 cgo、切法有出入（165/177），gse 慢约 2.2 倍，jiebago 慢约 5.5 倍；带词性每句约 38 µs，gse 与 gojieba 快 5–6 倍，因为词典外的词不跑词性模型（34/85、36/85），jiebago 慢约 25 倍；jieba-rs 0.11.0 的词性与 jieba.posseg 不同（功能试跑 47/85），不测，但它每句不到 1 µs，说明自己写的词性还有很大的优化余地（量时别的程序占了约 1.1–1.3 个核）。数据包 jieba-lang-zh 读入后 14.9 MB；gse 与 jiebago 载入同一词典后 Go 堆约 95–98 MB，gojieba 的词典在 C 的堆上，Go 的读数不含它。HanLP 没有量（Go 里没有实现，要另写），要不要做待维护者定。分词还没有性能目标，待维护者定。
- **日文分词与词性用自己写的**：照 MeCab 0.996 用 IPAdic，25.4 万行与 MeCab 逐词一致（用例 177/177、86/86）；kagome 用同一份 IPAdic，错在 〜 − 的字符对应与同代价时的取舍（175/177、83/86）。每句：分词 11.5 µs，kagome 慢约 6%（CPU 时间少约 7%，它分配得少）；带词性 12.0–12.7 µs，kagome 慢约 15%（量时别的程序占了约 1 个核）。数据包 ipadic-lang-ja 读入后 23.4 MB，kagome 的词典编进程序，常驻 93 MB。未知的符号照源文件标 名詞-サ変接続。UniDic（源文件 140 MB，超过 GitHub 单个文件的上限，内存里光连接代价就 72 MB）与 Sudachi（Go 里没有实现）没有做，结果里要不要给出原形与读音，都待维护者定。
- **语言识别用自己写的**：照 lingua-go 1.4.0 的高精度模式，不用五元组，与（改过两处的）lingua-go 在 13.9 万行上逐个一致。54 种共同语言上准确率 92.2%，lingua-go 高精度 92.7%、低精度 82.3%、whatlanggo 72.2%。每句约 45–46 µs（两轮 45.4、46.0 µs）；lingua-go 高精度慢约 4.2–4.3 倍，CPU 时间是自己写的约 9.6–9.8 倍（每种 n 元组开一个 goroutine），常驻内存 1022 MB（自己写的 81 MB）；低精度慢约 2.3 倍、常驻 57 MB，whatlanggo 慢约 2.3–2.5 倍（量时别的程序占了约 0.8 个核，`bench/results/2026-12-07-a766ea8/`）。fastText lid.176 不加：许可是 CC BY-SA 3.0，在 lingua 的语言上准确率低（78.0% 对 91.2%）。数据包用完整的一到四元组，75 种语言共 138.1 MB：只用三元组的包约 15 MB（照 2026-12-05 的整包估算），但准确率约 82%，比 92% 差得多，包又可以列进 `lazy`、第一次用到时才读入；语言识别还没有性能目标。
- **波动**：各部分的读数来自 `bench/results/` 下不同的几次测量，每次两轮，量时别的程序占的核数写在各部分里。`2026-12-04-cdbc9f5` 第 1 轮别的程序占了约 5.3 个核、第 2 轮约 0.8 个，第 1 轮多数读数慢 1.4–1.7 倍，同一轮内候选之间的先后两轮一致（全角与半角除外）。比较只看同一轮里的比例。
- **什么时候复测**：换 Go 或 x/text 的版本、改编解码的内层循环、改排序的查表与排序键时，复测相关的部分；换 CLDR 版本时重跑排序的对照。

## 版本

Go 1.27.4。

## 许可证

Apache-2.0。`tests/cases/segment-words.json`、`tests/cases/detect-language.json`、`bench/results/2026-12-05-jieba/`、`bench/results/2026-12-05-ipadic/` 与 `bench/results/2026-12-05-lingua/` 用到的句子来自 Tatoeba（https://tatoeba.org），许可是 CC BY 2.0 FR。
