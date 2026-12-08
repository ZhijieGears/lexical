package ops

import (
	"strings"
	"unicode"

	"github.com/ZhijieGears/lexical/gen"
	"golang.org/x/text/unicode/norm"
)

type RomanizeOptions struct {
	Japanese gen.RomanizeRequestJapanese
	Korean   gen.RomanizeRequestKorean
	Cyrillic gen.RomanizeRequestCyrillic
}

type script int

const (
	otherScript script = iota
	kanaScript
	hangulScript
	cyrillicScript
)

func scriptOf(r rune, inKana bool) script {
	switch {
	case isKana(r) || r == prolongedSound && inKana:
		return kanaScript
	case isHangul(r):
		return hangulScript
	case isCyrillic(r):
		return cyrillicScript
	}
	return otherScript
}

func Romanize(o RomanizeOptions, s string) gen.TextResult {
	sys := map[gen.RomanizeRequestJapanese]kanaSystem{
		gen.RomanizeRequestJapaneseHepburn: hepburn,
		gen.RomanizeRequestJapaneseKunrei:  kunrei,
		gen.RomanizeRequestJapaneseNihon:   nihon,
	}[o.Japanese]
	transliterate := o.Korean == gen.RomanizeRequestKoreanRevisedTransliteration
	bgn := o.Cyrillic == gen.RomanizeRequestCyrillicBgnPcgn
	rs := []rune(norm.NFC.String(s))
	var b strings.Builder
	for i := 0; i < len(rs); {
		sc := scriptOf(rs[i], false)
		if sc == otherScript {
			b.WriteRune(rs[i])
			i++
			continue
		}
		j := i + 1
		for j < len(rs) && (scriptOf(rs[j], sc == kanaScript) == sc || sc == cyrillicScript && isMark(rs[j])) {
			j++
		}
		switch sc {
		case kanaScript:
			b.WriteString(romanizeKana(sys, rs[i:j]))
		case hangulScript:
			b.WriteString(romanizeHangul(transliterate, rs[i:j]))
		case cyrillicScript:
			b.WriteString(romanizeCyrillic(bgn, rs[i:j:j]))
		case otherScript:
		}
		i = j
	}
	return gen.TextResult{Text: norm.NFC.String(b.String())}
}

// isMark tells whether r continues a Cyrillic letter: a combining mark, or the modifier apostrophe of ISO 9's Лʼ.
func isMark(r rune) bool { return unicode.Is(unicode.Mn, r) || r == 'ʼ' }
