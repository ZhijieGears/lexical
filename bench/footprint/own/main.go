package main

import (
	"github.com/ZhijieGears/lexical/gen"
	"github.com/ZhijieGears/lexical/ops"

	"github.com/ZhijieGears/lexical/bench/compare"
	"github.com/ZhijieGears/lexical/bench/footprint/measure"
)

func main() {
	o := ops.NormalizeOptions{Width: gen.NormalizeRequestWidthAll, Digits: true, Whitespace: true, Form: gen.NormalizeRequestFormNFKC}
	encodings := gen.Encoding("").AllValues()
	chinese := compare.OpenCC()
	py := compare.Pinyin()
	collation := compare.Collation()
	measure.Run(func(v string) {
		ops.Normalize(o, v)
		ops.MapPrivateUse(gen.PrivateUseRequestMappingGb18030, v)
		ops.Romanize(ops.RomanizeOptions{Japanese: gen.RomanizeRequestJapaneseHepburn, Korean: gen.RomanizeRequestKoreanRevised, Cyrillic: gen.RomanizeRequestCyrillicIso9}, v)
		ops.ConvertKana(gen.ConvertKanaRequestToKatakana, v)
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
		for _, lang := range compare.SortLanguages {
			_, _ = collation.Sort(ops.SortOptions{Language: lang, Strength: gen.SortRequestStrengthTertiary}, l)
		}
	})
}
