package ops

import (
	"strings"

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
var kanaSpellings = func() map[string][3]string {
	m := map[string][3]string{}
	same := func(kana, latin string) { m[kana] = [3]string{latin, latin, latin} }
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
	m["し"] = [3]string{"shi", "si", "si"}
	m["じ"] = [3]string{"ji", "zi", "zi"}
	m["ち"] = [3]string{"chi", "ti", "ti"}
	m["つ"] = [3]string{"tsu", "tu", "tu"}
	m["ぢ"] = [3]string{"ji", "zi", "di"}
	m["づ"] = [3]string{"zu", "zu", "du"}
	m["ふ"] = [3]string{"fu", "hu", "hu"}
	m["ゐ"] = [3]string{"i", "i", "wi"}
	m["ゑ"] = [3]string{"e", "e", "we"}
	m["を"] = [3]string{"o", "o", "wo"}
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
			m[c.kana+v.small] = [3]string{c.h + v.vowel, c.k + v.vowel, c.n + v.vowel}
		}
	}
	for _, c := range []struct{ kana, latin string }{
		{"く", "kw"}, {"ぐ", "gw"}, {"つ", "ts"}, {"ふ", "f"}, {"ゔ", "v"},
	} {
		for _, v := range []struct{ small, vowel string }{{"ぁ", "a"}, {"ぃ", "i"}, {"ぇ", "e"}, {"ぉ", "o"}} {
			same(c.kana+v.small, c.latin+v.vowel)
		}
	}
	m["くゎ"] = [3]string{"kwa", "kwa", "kwa"}
	m["ぐゎ"] = [3]string{"gwa", "gwa", "gwa"}
	for kana, latin := range map[string]string{
		"てぃ": "ti", "でぃ": "di", "てゅ": "tyu", "でゅ": "dyu", "とぅ": "tu", "どぅ": "du", "ふゅ": "fyu",
		"ゔゅ": "vyu", "いぇ": "ye", "うぃ": "wi", "うぇ": "we", "うぉ": "wo",
	} {
		same(kana, latin)
	}
	return m
}()

// toHiragana: ヷ ヸ ヹ ヺ (U+30F7–U+30FA) are わ ゐ ゑ を with the voiced mark, va vi ve vo in
// https://www.unicode.org/charts/PDF/U30A0.pdf.
func toHiragana(r rune) (string, bool) {
	switch {
	case r >= 0x3041 && r <= 0x3096:
		return string(r), true
	case r >= 0x30a1 && r <= 0x30f6:
		return string(r - 0x60), true
	case r >= 0x30f7 && r <= 0x30fa:
		return [...]string{"ゔぁ", "ゔぃ", "ゔぇ", "ゔぉ"}[r-0x30f7], true
	}
	return "", false
}

const prolongedSound = 'ー'

var (
	macron     = map[byte]string{'a': "ā", 'i': "ī", 'u': "ū", 'e': "ē", 'o': "ō"}
	circumflex = map[byte]string{'a': "â", 'i': "î", 'u': "û", 'e': "ê", 'o': "ô"}
)

type kanaUnit struct {
	latin string
	kana  string
}

// romanizeKana: sokuon, hatsuon and long vowels follow notes 2–5 of
// https://assets.publishing.service.gov.uk/media/5ab4e1e3ed915d78b9a459de/ROMANIZATION_OF_JAPANESE_KANA.pdf and the そえがき of the Cabinet Notice No. 1 of 1954
// (n' before a vowel or y, doubled consonants, ^ for long vowels).
func romanizeKana(sys kanaSystem, run []rune) string {
	var units []kanaUnit
	for i := 0; i < len(run); {
		if run[i] == prolongedSound {
			units = append(units, kanaUnit{kana: "ー"})
			i++
			continue
		}
		first, _ := toHiragana(run[i])
		if i+1 < len(run) {
			if second, ok := toHiragana(run[i+1]); ok {
				if sp, ok := kanaSpellings[first+second]; ok {
					units = append(units, kanaUnit{latin: sp[sys], kana: first + second})
					i += 2
					continue
				}
			}
		}
		units = append(units, kanaUnit{latin: kanaSpellings[first][sys], kana: first})
		i++
	}
	marks := macron
	if sys != hepburn {
		marks = circumflex
	}
	var b strings.Builder
	lastVowel := func() byte {
		s := b.String()
		if s == "" {
			return 0
		}
		c := s[len(s)-1]
		if strings.IndexByte("aiueo", c) >= 0 {
			return c
		}
		return 0
	}
	long := false
	for i, u := range units {
		switch u.kana {
		case "ー":
			if v := lastVowel(); v != 0 && !long {
				s := b.String()
				b.Reset()
				b.WriteString(s[:len(s)-1] + marks[v])
				long = true
			} else {
				b.WriteRune(prolongedSound)
			}
			continue
		case "っ":
			if i+1 < len(units) && units[i+1].latin != "" && strings.IndexByte("aiueo", units[i+1].latin[0]) < 0 {
				next := units[i+1].latin
				if strings.HasPrefix(next, "ch") {
					b.WriteByte('t')
				} else {
					b.WriteByte(next[0])
				}
			}
			long = false
			continue
		case "ん":
			b.WriteString("n")
			if i+1 < len(units) && units[i+1].latin != "" && strings.IndexByte("aiueoy", units[i+1].latin[0]) >= 0 {
				b.WriteByte('\'')
			}
			long = false
			continue
		}
		if v := lastVowel(); v != 0 && !long && len(u.kana) == len("あ") {
			lengthen := false
			switch u.kana {
			case "あ":
				lengthen = v == 'a'
			case "う":
				lengthen = v == 'u' || v == 'o'
			case "え":
				lengthen = v == 'e'
			case "お":
				lengthen = v == 'o'
			}
			if lengthen {
				s := b.String()
				b.Reset()
				b.WriteString(s[:len(s)-1] + marks[v])
				long = true
				continue
			}
		}
		b.WriteString(u.latin)
		long = false
	}
	return b.String()
}

func isKana(r rune) bool {
	_, ok := toHiragana(r)
	return ok
}
