package compare

import (
	"strings"
	"sync"

	"github.com/abadojack/whatlanggo"
	"github.com/pemistahl/lingua-go"

	"github.com/ZhijieGears/lexical/data"
	"github.com/ZhijieGears/lexical/ops"
)

var LanguageID = sync.OnceValue(func() *ops.LanguageID {
	id, err := data.LanguageIDOf(packs("lingua")[""])
	if err != nil {
		panic(err)
	}
	return id
})

func allLanguages(c map[string]any) bool {
	_, ok := c["params"]
	return !ok
}

const undetermined = "null"

func ownLanguage(_ map[string]any, v string) string {
	if l, ok := LanguageID().Detect(v, ops.AllLanguages()); ok {
		return ops.LinguaLanguages[l].Code
	}
	return undetermined
}

func whatlangLanguage(_ map[string]any, v string) string {
	info := whatlanggo.Detect(v)
	if info.Lang < 0 {
		return undetermined
	}
	return info.Lang.Iso6391()
}

func linguaLanguage(d func() lingua.LanguageDetector) func(map[string]any, string) string {
	return func(_ map[string]any, v string) string {
		l, ok := d().DetectLanguageOf(v)
		if !ok {
			return undetermined
		}
		return strings.ToLower(l.IsoCode639_1().String())
	}
}

var (
	Lingua = sync.OnceValue(func() lingua.LanguageDetector {
		return lingua.NewLanguageDetectorBuilder().FromAllLanguages().WithPreloadedLanguageModels().Build()
	})
	LinguaLow = sync.OnceValue(func() lingua.LanguageDetector {
		return lingua.NewLanguageDetectorBuilder().FromAllLanguages().WithPreloadedLanguageModels().WithLowAccuracyMode().Build()
	})
)

var languageCandidates = []Candidate{
	{Own, ownLanguage, "own"},
	{"abadojack/whatlanggo", whatlangLanguage, "whatlanggo"},
	{"pemistahl/lingua-go", linguaLanguage(Lingua), "lingua-go"},
	{"pemistahl/lingua-go（低精度模式）", linguaLanguage(LinguaLow), "lingua-go-low"},
}
