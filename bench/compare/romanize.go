package compare

import (
	"strings"
	"unicode"

	"github.com/essentialkaos/translit/v3"
	"github.com/goark/krconv"
	gojpkana "github.com/gojp/kana"
	"github.com/mehanizm/iuliia-go"
	kanatools "github.com/mochi-co/kana-tools"
	"github.com/yosida95/romaji"

	"github.com/ZhijieGears/lexical/gen"
	"github.com/ZhijieGears/lexical/ops"
)

func romanizeOptions(c map[string]any) ops.RomanizeOptions {
	return ops.RomanizeOptions{
		Japanese: gen.RomanizeRequestJapanese(param(c, "japanese", "hepburn")),
		Korean:   gen.RomanizeRequestKorean(param(c, "korean", "revised")),
		Cyrillic: gen.RomanizeRequestCyrillic(param(c, "cyrillic", "iso9")),
	}
}

func ownRomanize(c map[string]any, v string) string { return ops.Romanize(romanizeOptions(c), v).Text }

func hasScript(t *unicode.RangeTable) func(map[string]any) bool {
	return func(c map[string]any) bool {
		return strings.ContainsFunc(str(c["value"]), func(r rune) bool { return unicode.Is(t, r) })
	}
}

var (
	hasKana     = func(c map[string]any) bool { return hasScript(unicode.Hiragana)(c) || hasScript(unicode.Katakana)(c) }
	hasHangul   = hasScript(unicode.Hangul)
	hasCyrillic = hasScript(unicode.Cyrillic)
)

func krconvRomanize(_ map[string]any, v string) string { return krconv.Convert(v) }

func kanaToolsRomanize(_ map[string]any, v string) string { return kanatools.ToRomaji(v, true) }

func gojpRomanize(_ map[string]any, v string) string { return gojpkana.KanaToRomaji(v) }

// yosida95/romaji v0.0.0-20231016095711-a64b218381e0: FromKanaHepburn reads katakana only (its doc comment).
func yosidaRomanize(_ map[string]any, v string) string {
	return romaji.FromKanaHepburn(ops.ConvertKana(gen.ConvertKanaRequestToKatakana, v).Text)
}

func iuliiaRomanize(c map[string]any, v string) string {
	if romanizeOptions(c).Cyrillic == gen.RomanizeRequestCyrillicBgnPcgn {
		return iuliia.Bgn_pcgn.Translate(v)
	}
	return iuliia.Gost_779.Translate(v)
}

func translitRomanize(c map[string]any, v string) string {
	if romanizeOptions(c).Cyrillic == gen.RomanizeRequestCyrillicBgnPcgn {
		return translit.BGN(v)
	}
	return translit.ISO9A(v)
}
