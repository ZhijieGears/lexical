# lexical

按语言与文字处理文本，只用词典与规则，不用模型。每个操作收一批值（最多 1000 个）：转换值的操作按顺序给出每个值的结果，排序给出排好的下标；错误只用于整个请求无法处理的情况。

- 契约：[`contract/openapi.yaml`](contract/openapi.yaml)；清单：[`gear.yaml`](gear.yaml)。
- 各语言的实现都要通过的用例：`tests/cases/`。
- Go：`github.com/ZhijieGears/lexical`；`lexical.New()` 实现生成的 `gen.Handler`，launchpad 在进程内直接调，远程调用用 `gen.Client`，签名相同。
- 单独运行：`gear-lexical serve --socket PATH` 或 `--port N`；`/healthz`、`/manifest` 与 `Gear-Timeout` 头来自 [gearkit](https://github.com/ZhijieGears/gearkit)。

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
- `sortTexts`：按一种语言的规则排序（Unicode 排序算法与 CLDR 的规则），给出排好的下标；中文默认按拼音，`zh-u-co-stroke` 与繁体按笔画。现在的规则是 CLDR 23，与现行的 CLDR 48 有出入（见 `candidates.yaml`）。

每个功能做到了哪一步、依据哪些标准与法规、比过哪些候选、选了哪个：[`candidates.yaml`](candidates.yaml)。

## 性能目标

服务的需求：launchpad 在同一进程里调，用在表单与导入的文本、检索前的处理上，一次请求最多 1000 个值，要求与界面的一次往返相比可以忽略。

- 规范化：100 个字以内的值每个 5 µs 以内，每个值分配的内存不超过输入长度的 4 倍；
- 字符集转换：每 KiB 输入 20 µs 以内；
- 排序：1000 个短文本一次 2 ms 以内；
- 整个包的常驻内存 2 MiB 以内：各编码的码表在第一次用到时才建，全部编码都用过时约 1.2 MiB（随语言与功能增多再定）。

## 候选与选择

用 devkit 的 `gearbench` 量（用法与 `bench/` 的约定见 devkit 的 README），原始输出在 `bench/results/`。

## 版本

Go 1.27.4。

## 许可证

Apache-2.0。
