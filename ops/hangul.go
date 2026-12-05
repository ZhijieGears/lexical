package ops

import "strings"

// Hangul syllables are composed as 0xAC00 + (initial×21 + vowel)×28 + final (The Unicode Standard, Section 3.12).
const (
	hangulFirst = 0xac00
	hangulLast  = 0xd7a3
)

func isHangul(r rune) bool { return r >= hangulFirst && r <= hangulLast }

// The letters of the Revised Romanization of Korean, chapter 2 (https://www.korean.go.kr/front_eng/roman/roman_01.do),
// in the Unicode order of initials, vowels and finals.
var (
	hangulInitials      = [19]string{"g", "kk", "n", "d", "tt", "r", "m", "b", "pp", "s", "ss", "", "j", "jj", "ch", "k", "t", "p", "h"}
	hangulVowels        = [21]string{"a", "ae", "ya", "yae", "eo", "e", "yeo", "ye", "o", "wa", "wae", "oe", "yo", "u", "wo", "we", "wi", "yu", "eu", "ui", "i"}
	hangulFinalLetters  = [28]string{"", "g", "kk", "gs", "n", "nj", "nh", "d", "l", "lg", "lm", "lb", "ls", "lt", "lp", "lh", "m", "b", "bs", "s", "ss", "ng", "j", "ch", "k", "t", "p", "h"}
	hangulFinalSounds   = [28]string{"", "k", "k", "k", "n", "n", "n", "t", "l", "k", "m", "l", "l", "l", "p", "l", "m", "p", "p", "t", "t", "ng", "t", "t", "k", "t", "p", "t"}
	hangulFinalCarryOns = [28][2]int{
		{0, -1},
		{0, iG},
		{0, iKK},
		{fG, iS},
		{0, iN},
		{fN, iJ},
		{0, iN},
		{0, iD},
		{0, iR},
		{fL, iG},
		{fL, iM},
		{fL, iB},
		{fL, iS},
		{fL, iT},
		{fL, iP},
		{0, iR},
		{0, iM},
		{0, iB},
		{fB, iS},
		{0, iS},
		{0, iSS},
		{0, -1},
		{0, iJ},
		{0, iCH},
		{0, iK},
		{0, iT},
		{0, iP},
		{0, iSilent},
	}
)

const (
	iG, iKK, iN, iD, iR, iM, iB, iS, iSS, iSilent, iJ, iCH, iK, iT, iP, iH = 0, 1, 2, 3, 5, 6, 7, 9, 10, 11, 12, 14, 15, 16, 17, 18
	fG, fN, fNH, fD, fL, fLH, fB, fNG, fT, fH                              = 1, 4, 6, 7, 8, 15, 17, 21, 25, 27
	vI                                                                     = 20
)

type syllable struct{ initial, vowel, final int }

func decompose(r rune) syllable {
	n := int(r - hangulFirst)
	return syllable{initial: n / 588, vowel: n % 588 / 28, final: n % 28}
}

func romanizeHangul(transliterate bool, run []rune) string {
	ss := make([]syllable, len(run))
	for i, r := range run {
		ss[i] = decompose(r)
	}
	var b strings.Builder
	if transliterate {
		// Chapter 3, article 8 of https://www.korean.go.kr/front_eng/roman/roman_01.do: letter for letter, ㄱ ㄷ ㅂ ㄹ always g d b l, a silent ㅇ inside a word as a hyphen.
		for i, s := range ss {
			switch {
			case s.initial == iR:
				b.WriteString("l")
			case s.initial == iSilent && i > 0:
				b.WriteString("-")
			default:
				b.WriteString(hangulInitials[s.initial])
			}
			b.WriteString(hangulVowels[s.vowel])
			b.WriteString(hangulFinalLetters[s.final])
		}
		return b.String()
	}
	initial := hangulInitials[ss[0].initial]
	for i := range ss {
		b.WriteString(initial)
		b.WriteString(hangulVowels[ss[i].vowel])
		if i+1 == len(ss) {
			b.WriteString(hangulFinalSounds[ss[i].final])
			break
		}
		var final string
		final, initial = hangulBoundary(ss[i].final, ss[i+1])
		b.WriteString(final)
	}
	return b.String()
}

// hangulBoundary spells the final of one syllable and the initial of the next as the standard writes the sound
// changes between them (chapter 3, article 1): carrying a final over to a silent ㅇ, palatalisation of ㄷ and ㅌ
// before 이, aspiration next to ㅎ, and the assimilations of table 3 of
// https://assets.publishing.service.gov.uk/media/6329b09f8fa8f53cb8a85db8/ROMANIZATION_OF_KOREAN-__MOCT_for_ROK.pdf,
// taking ll for ㄴ before ㄹ and the h of nouns for ㄱ ㄷ ㅂ before ㅎ.
func hangulBoundary(final int, next syllable) (string, string) {
	init := next.initial
	if final == 0 {
		return "", hangulInitials[init]
	}
	if init == iSilent {
		carry := hangulFinalCarryOns[final]
		if carry[1] < 0 {
			return hangulFinalSounds[final], ""
		}
		moved := carry[1]
		if next.vowel == vI {
			switch moved {
			case iD:
				moved = iJ
			case iT:
				moved = iCH
			}
		}
		return hangulFinalSounds[carry[0]], hangulInitials[moved]
	}
	if final == fH || final == fNH || final == fLH {
		rest := map[int]string{fH: "", fNH: "n", fLH: "l"}[final]
		switch init {
		case iG:
			return rest, "k"
		case iD:
			return rest, "t"
		case iJ:
			return rest, "ch"
		case iS:
			return rest, "ss"
		case iN:
			if final == fLH {
				return "l", "l"
			}
			return "n", "n"
		}
		if final == fH {
			final = fT
		}
	}
	sound := hangulFinalSounds[final]
	switch init {
	case iH:
		if (final == fD || final == fT) && next.vowel == vI {
			return "", "ch"
		}
	case iN, iM:
		if nasal, ok := map[string]string{"k": "ng", "t": "n", "p": "m"}[sound]; ok {
			sound = nasal
		}
		if sound == "l" && init == iN {
			return "l", "l"
		}
	case iR:
		switch sound {
		case "n", "l":
			return "l", "l"
		case "k", "ng":
			return "ng", "n"
		case "t":
			return "n", "n"
		case "m", "p":
			return "m", "n"
		}
	case iG:
		if sound == "n" {
			return "n-", "g"
		}
	case iK, iT, iP:
		if sound == hangulInitials[init] {
			return sound + "-", hangulInitials[init]
		}
	}
	return sound, hangulInitials[init]
}
