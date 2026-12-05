package main

import (
	"time"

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
	dates := compare.Dates()
	jieba := compare.Jieba()
	ipadic := compare.IPADIC()
	languageID := compare.LanguageID()
	languages := ops.AllLanguages()
	reference := time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)
	measure.Run(func(v string) {
		ops.Normalize(o, v)
		ops.MapPrivateUse(gen.PrivateUseRequestMappingGb18030, v)
		ops.Romanize(ops.RomanizeOptions{Japanese: gen.RomanizeRequestJapaneseHepburn, Korean: gen.RomanizeRequestKoreanRevised, Cyrillic: gen.RomanizeRequestCyrillicIso9}, v)
		for _, lang := range []string{"en", "zh", "de", "ja", "es"} {
			dates.Normalize(ops.DateOptions{Language: lang, Reference: reference}, v)
		}
		ops.ConvertKana(gen.ConvertKanaRequestToKatakana, v)
		jieba.Cut(v, false)
		jieba.Cut(v, true)
		ipadic.Cut(v, true)
		languageID.Detect(v, languages)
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
