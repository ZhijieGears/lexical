package main

import (
	"github.com/ZhijieGears/lexical/gen"
	"github.com/ZhijieGears/lexical/ops"

	"github.com/ZhijieGears/lexical/bench/compare"
	"github.com/ZhijieGears/lexical/bench/footprint/measure"
)

var languages = []string{"cs", "de", "en", "es", "fi", "fr", "ja", "sv", "tr", "und", "zh", "zh-Hant", "zh-u-co-stroke"}

func main() {
	o := ops.NormalizeOptions{Width: gen.NormalizeRequestWidthAll, Digits: true, Whitespace: true, Form: gen.NormalizeRequestFormNFKC}
	encodings := gen.Encoding("").AllValues()
	chinese := compare.OpenCC()
	py := compare.Pinyin()
	measure.Run(func(v string) {
		ops.Normalize(o, v)
		ops.MapPrivateUse(gen.PrivateUseRequestMappingGb18030, v)
		py.Convert(ops.PinyinOptions{Style: gen.PinyinRequestStyleMarks, Separator: " "}, v)
		for _, c := range chinese {
			c.Full.Convert(v)
			c.FontSafe.Convert(v)
		}
		for _, e := range encodings {
			ops.Decode(e, []byte(v))
			ops.Encode(e, v)
		}
	}, func(l []string) {
		for _, lang := range languages {
			ops.Sort(ops.SortOptions{Language: lang, Strength: gen.SortRequestStrengthTertiary}, l)
		}
	})
}
