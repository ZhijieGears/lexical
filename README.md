# lexical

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

每个功能做到了哪一步、依据哪些标准与法规、比过哪些候选、选了哪个：[`candidates.yaml`](candidates.yaml)。

## 性能目标

## 候选与选择

用 devkit 的 `gearbench` 量（用法与 `bench/` 的约定见 devkit 的 README），原始输出在 `bench/results/`。

## 版本

Go 1.27.4。

## 许可证

Apache-2.0。
