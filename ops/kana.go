package ops

import (
	"strings"
	"unicode/utf8"

	"github.com/ZhijieGears/lexical/gen"
)

// ConvertKana: each katakana is 0x60 after its hiragana in https://www.unicode.org/charts/PDF/U3040.pdf and
// https://www.unicode.org/charts/PDF/U30A0.pdf (U+3041–U+3096 and U+30A1–U+30F6, U+309D–U+309E and U+30FD–U+30FE).
func ConvertKana(to gen.ConvertKanaRequestTo, s string) gen.TextResult {
	return gen.TextResult{Text: strings.Map(func(r rune) rune {
		switch to {
		case gen.ConvertKanaRequestToKatakana:
			if r >= 0x3041 && r <= 0x3096 || r == 0x309d || r == 0x309e {
				return r + 0x60
			}
		case gen.ConvertKanaRequestToHiragana:
			if r >= 0x30a1 && r <= 0x30f6 || r == 0x30fd || r == 0x30fe {
				return r - 0x60
			}
		}
		return r
	}, s)}
}

type kanaSystem int

const (
	hepburn kanaSystem = iota
	kunrei
	nihon
)

// kanaSpellings holds the spelling of each kana and kana pair in hiragana, for hepburn, kunrei and nihon: the
// Hepburn spellings are tables 1 and 2 of
// https://assets.publishing.service.gov.uk/media/5ab4e1e3ed915d78b9a459de/ROMANIZATION_OF_JAPANESE_KANA.pdf; the
// Kunrei-shiki ones are table 1 of the Cabinet Notice No. 1 of 1954 (ローマ字のつづり方), the Nihon-shiki ones add
// di, du, dya, kwa, wi, we, wo of its table 2. The notice leaves the spelling of the sounds of loanwords free; those
// take the BGN/PCGN spellings, with sy-, zy-, ty- where Kunrei-shiki writes the row so.
var kanaSpellings = lazy[map[[2]rune][3]string]{build: buildKanaSpellings}

func buildKanaSpellings() map[[2]rune][3]string {
	m := map[[2]rune][3]string{}
	same := func(kana, latin string) { m[kanaKey(kana)] = [3]string{latin, latin, latin} }
	for _, row := range []struct{ kana, latin string }{
		{"あいうえお", "a i u e o"},
		{"かきくけこ", "ka ki ku ke ko"},
		{"がぎぐげご", "ga gi gu ge go"},
		{"さすせそ", "sa su se so"},
		{"ざずぜぞ", "za zu ze zo"},
		{"たてと", "ta te to"},
		{"だでど", "da de do"},
		{"なにぬねの", "na ni nu ne no"},
		{"はひへほ", "ha hi he ho"},
		{"ばびぶべぼ", "ba bi bu be bo"},
		{"ぱぴぷぺぽ", "pa pi pu pe po"},
		{"まみむめも", "ma mi mu me mo"},
		{"やゆよ", "ya yu yo"},
		{"らりるれろ", "ra ri ru re ro"},
		{"わ", "wa"},
		{"ん", "n"},
		{"ぁぃぅぇぉ", "a i u e o"},
		{"ゃゅょ", "ya yu yo"},
		{"ゎ", "wa"},
		{"ゕゖ", "ka ke"},
		{"ゔ", "vu"},
	} {
		latin := strings.Fields(row.latin)
		for i, r := range []rune(row.kana) {
			same(string(r), latin[i])
		}
	}
	m[kanaKey("し")] = [3]string{"shi", "si", "si"}
	m[kanaKey("じ")] = [3]string{"ji", "zi", "zi"}
	m[kanaKey("ち")] = [3]string{"chi", "ti", "ti"}
	m[kanaKey("つ")] = [3]string{"tsu", "tu", "tu"}
	m[kanaKey("ぢ")] = [3]string{"ji", "zi", "di"}
	m[kanaKey("づ")] = [3]string{"zu", "zu", "du"}
	m[kanaKey("ふ")] = [3]string{"fu", "hu", "hu"}
	m[kanaKey("ゐ")] = [3]string{"i", "i", "wi"}
	m[kanaKey("ゑ")] = [3]string{"e", "e", "we"}
	m[kanaKey("を")] = [3]string{"o", "o", "wo"}
	for _, c := range []struct{ kana, h, k, n string }{
		{"き", "ky", "ky", "ky"},
		{"ぎ", "gy", "gy", "gy"},
		{"し", "sh", "sy", "sy"},
		{"じ", "j", "zy", "zy"},
		{"ち", "ch", "ty", "ty"},
		{"ぢ", "j", "zy", "dy"},
		{"に", "ny", "ny", "ny"},
		{"ひ", "hy", "hy", "hy"},
		{"び", "by", "by", "by"},
		{"ぴ", "py", "py", "py"},
		{"み", "my", "my", "my"},
		{"り", "ry", "ry", "ry"},
	} {
		for _, v := range []struct{ small, vowel string }{{"ゃ", "a"}, {"ゅ", "u"}, {"ょ", "o"}, {"ぇ", "e"}} {
			m[kanaKey(c.kana+v.small)] = [3]string{c.h + v.vowel, c.k + v.vowel, c.n + v.vowel}
		}
	}
	for _, c := range []struct{ kana, latin string }{
		{"く", "kw"}, {"ぐ", "gw"}, {"つ", "ts"}, {"ふ", "f"}, {"ゔ", "v"},
	} {
		for _, v := range []struct{ small, vowel string }{{"ぁ", "a"}, {"ぃ", "i"}, {"ぇ", "e"}, {"ぉ", "o"}} {
			same(c.kana+v.small, c.latin+v.vowel)
		}
	}
	m[kanaKey("くゎ")] = [3]string{"kwa", "kwa", "kwa"}
	m[kanaKey("ぐゎ")] = [3]string{"gwa", "gwa", "gwa"}
	for kana, latin := range map[string]string{
		"てぃ": "ti", "でぃ": "di", "てゅ": "tyu", "でゅ": "dyu", "とぅ": "tu", "どぅ": "du", "ふゅ": "fyu",
		"ゔゅ": "vyu", "いぇ": "ye", "うぃ": "wi", "うぇ": "we", "うぉ": "wo",
	} {
		same(kana, latin)
	}
	return m
}

func kanaKey(kana string) [2]rune {
	var k [2]rune
	copy(k[:], []rune(kana))
	return k
}

func isKana(r rune) bool { return r >= 0x3041 && r <= 0x3096 || r >= 0x30a1 && r <= 0x30fa }

// appendHiragana: ヷ ヸ ヹ ヺ (U+30F7–U+30FA) are わ ゐ ゑ を with the voiced mark, va vi ve vo in
// https://www.unicode.org/charts/PDF/U30A0.pdf.
func appendHiragana(h []rune, r rune) []rune {
	switch {
	case r >= 0x30a1 && r <= 0x30f6:
		return append(h, r-0x60)
	case r >= 0x30f7 && r <= 0x30fa:
		return append(h, 'ゔ', [...]rune{'ぁ', 'ぃ', 'ぇ', 'ぉ'}[r-0x30f7])
	}
	return append(h, r)
}

const prolongedSound = 'ー'

func longVowel(v byte, circumflex bool) string {
	i := strings.IndexByte("aiueo", v)
	if circumflex {
		return [...]string{"â", "î", "û", "ê", "ô"}[i]
	}
	return [...]string{"ā", "ī", "ū", "ē", "ō"}[i]
}

type kanaUnit struct {
	latin string
	kana  [2]rune
}

// romanizeKana: sokuon, hatsuon and long vowels follow notes 2–5 of
// https://assets.publishing.service.gov.uk/media/5ab4e1e3ed915d78b9a459de/ROMANIZATION_OF_JAPANESE_KANA.pdf and the そえがき of the Cabinet Notice No. 1 of 1954
// (n' before a vowel or y, doubled consonants, ^ for long vowels).
func romanizeKana(sys kanaSystem, run []rune) string {
	hira := make([]rune, 0, len(run)+2)
	for _, r := range run {
		hira = appendHiragana(hira, r)
	}
	spellings := kanaSpellings.get()
	units := make([]kanaUnit, 0, len(hira))
	for i := 0; i < len(hira); {
		if i+1 < len(hira) {
			if sp, ok := spellings[[2]rune{hira[i], hira[i+1]}]; ok {
				units = append(units, kanaUnit{latin: sp[sys], kana: [2]rune{hira[i], hira[i+1]}})
				i += 2
				continue
			}
		}
		units = append(units, kanaUnit{latin: spellings[[2]rune{hira[i]}][sys], kana: [2]rune{hira[i]}})
		i++
	}
	circumflex := sys != hepburn
	out := make([]byte, 0, len(units)*3) // equivalent mutant: ARITHMETIC_BASE: only the capacity
	lastVowel := func() byte {
		if len(out) > 0 && strings.IndexByte("aiueo", out[len(out)-1]) >= 0 {
			return out[len(out)-1]
		}
		return 0
	}
	// A lengthened vowel is written with a macron or circumflex, which is not a vowel lastVowel reads, so a long vowel
	// is never lengthened again.
	for i, u := range units {
		switch u.kana {
		case [2]rune{prolongedSound}:
			if v := lastVowel(); v != 0 {
				out = append(out[:len(out)-1], longVowel(v, circumflex)...)
			} else {
				out = utf8.AppendRune(out, prolongedSound)
			}
			continue
		case [2]rune{'っ'}:
			if i+1 < len(units) && units[i+1].latin != "" && strings.IndexByte("aiueo", units[i+1].latin[0]) < 0 {
				next := units[i+1].latin
				if strings.HasPrefix(next, "ch") {
					out = append(out, 't')
				} else {
					out = append(out, next[0])
				}
			}
			continue
		case [2]rune{'ん'}:
			out = append(out, 'n')
			if i+1 < len(units) && units[i+1].latin != "" && strings.IndexByte("aiueoy", units[i+1].latin[0]) >= 0 {
				out = append(out, '\'')
			}
			continue
		}
		if v := lastVowel(); v != 0 && u.kana[1] == 0 {
			lengthen := false
			switch u.kana[0] {
			case 'あ':
				lengthen = v == 'a'
			case 'う':
				lengthen = v == 'u' || v == 'o'
			case 'え':
				lengthen = v == 'e'
			case 'お':
				lengthen = v == 'o'
			}
			if lengthen {
				out = append(out[:len(out)-1], longVowel(v, circumflex)...)
				continue
			}
		}
		out = append(out, u.latin...)
	}
	return string(out)
}
