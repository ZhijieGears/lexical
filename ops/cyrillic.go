package ops

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// iso9Pairs is the ISO 9:1995 table (all three of its tables, Slavic and non-Slavic letters), Cyrillic then Latin,
// in NFC, as https://en.wikipedia.org/wiki/ISO_9 lists it; where the table gives a comma below or a cedilla, the
// comma below.
var iso9Pairs = []string{
	"А", "A", "а", "a", "Ӓ", "Ä", "ӓ", "ä", "А̄̈", "Ạ̈", "а̄̈", "ạ̈",
	"Ӑ", "Ă", "ӑ", "ă", "А̄", "Ā", "а̄", "ā", "Ӕ", "Æ", "ӕ", "æ",
	"А́", "Á", "а́", "á", "А̊", "Å", "а̊", "å", "Б", "B", "б", "b",
	"В", "V", "в", "v", "Г", "G", "г", "g", "Ґ", "G̀", "ґ", "g̀",
	"Ѓ", "Ǵ", "ѓ", "ǵ", "Ғ", "Ġ", "ғ", "ġ", "Ҕ", "Ğ", "ҕ", "ğ",
	"Һ", "Ḥ", "һ", "ḥ", "Д", "D", "д", "d", "Ђ", "Đ", "ђ", "đ",
	"Е", "E", "е", "e", "Ӗ", "Ĕ", "ӗ", "ĕ", "Ё", "Ë", "ё", "ë",
	"Є", "Ê", "є", "ê", "Ж", "Ž", "ж", "ž", "Җ", "Ž̦", "җ", "ž̦",
	"Ӝ", "Z̄", "ӝ", "z̄", "Ӂ", "Z̆", "ӂ", "z̆", "З", "Z", "з", "z",
	"Ҙ", "Z̦", "ҙ", "z̦", "Ӟ", "Z̈", "ӟ", "z̈", "Ӡ", "Ź", "ӡ", "ź",
	"Ѕ", "Ẑ", "ѕ", "ẑ", "И", "I", "и", "i", "Ӣ", "Ī", "ӣ", "ī",
	"И́", "Í", "и́", "í", "Ӥ", "Î", "ӥ", "î", "Й", "J", "й", "j",
	"І", "Ì", "і", "ì", "Ї", "Ï", "ї", "ï", "І̵", "Ǐ", "і̵", "ǐ",
	"Ј", "J̌", "ј", "ǰ", "Ј̵", "J́", "ј̵", "j́", "К", "K", "к", "k",
	"Ќ", "Ḱ", "ќ", "ḱ", "Ӄ", "Ḳ", "ӄ", "ḳ", "Ҝ", "K̂", "ҝ", "k̂",
	"Ҡ", "Ǩ", "ҡ", "ǩ", "Ҟ", "K̄", "ҟ", "k̄", "Қ", "K̦", "қ", "k̦",
	"К̨", "K̀", "к̨", "k̀", "Ԛ", "Q", "ԛ", "q", "Л", "L", "л", "l",
	"Лʼ", "Ĺ", "лʼ", "ĺ", "Љ", "L̂", "љ", "l̂", "Ԡ", "L̦", "ԡ", "l̦",
	"М", "M", "м", "m", "Н", "N", "н", "n", "Њ", "N̂", "њ", "n̂",
	"Ң", "N̦", "ң", "n̦", "Ӊ", "Ṇ", "ӊ", "ṇ", "Ҥ", "Ṅ", "ҥ", "ṅ",
	"Н̨", "Ǹ", "н̨", "ǹ", "Ԣ", "Ń", "ԣ", "ń", "Ӈ", "Ň", "ӈ", "ň",
	"Н̄", "N̄", "н̄", "n̄", "О", "O", "о", "o", "Ӧ", "Ö", "ӧ", "ö",
	"Ө", "Ô", "ө", "ô", "Ӫ", "Ő", "ӫ", "ő", "О̄̈", "Ọ̈", "о̄̈", "ọ̈",
	"Ҩ", "Ò", "ҩ", "ò", "О́", "Ó", "о́", "ó", "О̄", "Ō", "о̄", "ō",
	"П", "P", "п", "p", "Ҧ", "Ṕ", "ҧ", "ṕ", "Ԥ", "P̀", "ԥ", "p̀",
	"Р", "R", "р", "r", "С", "S", "с", "s", "Ҫ", "Ș", "ҫ", "ș",
	"С̀", "S̀", "с̀", "s̀", "Т", "T", "т", "t", "Ћ", "Ć", "ћ", "ć",
	"Т̧", "T̀", "т̧", "t̀", "Т̌", "Ť", "т̌", "ť", "Ҭ", "Ț", "ҭ", "ț",
	"У", "U", "у", "u", "Ӱ", "Ü", "ӱ", "ü", "Ӯ", "Ū", "ӯ", "ū",
	"Ў", "Ŭ", "ў", "ŭ", "Ӳ", "Ű", "ӳ", "ű", "У́", "Ú", "у́", "ú",
	"Ӯ̈", "Ụ̈", "ӯ̈", "ụ̈", "Ү", "Ù", "ү", "ù", "Ұ", "U̇", "ұ", "u̇",
	"Ӱ̄", "Ụ̄", "ӱ̄", "ụ̄", "Ԝ", "W", "ԝ", "w", "Ф", "F", "ф", "f",
	"Х", "H", "х", "h", "Ҳ", "H̦", "ҳ", "h̦", "Ц", "C", "ц", "c",
	"Ҵ", "C̄", "ҵ", "c̄", "Џ", "D̂", "џ", "d̂", "Ч", "Č", "ч", "č",
	"Ҷ", "C̦", "ҷ", "c̦", "Ӌ", "C̣", "ӌ", "c̣", "Ӵ", "C̈", "ӵ", "c̈",
	"Ҹ", "Ĉ", "ҹ", "ĉ", "Ч̀", "C̀", "ч̀", "c̀", "Ҽ", "C̆", "ҽ", "c̆",
	"Ҿ", "C̨̆", "ҿ", "c̨̆", "Ш", "Š", "ш", "š", "Щ", "Ŝ", "щ", "ŝ",
	"Ъ", "ʺ", "ъ", "ʺ", "Ы", "Y", "ы", "y", "Ӹ", "Ÿ", "ӹ", "ÿ",
	"Ы̄", "Ȳ", "ы̄", "ȳ", "Ь", "ʹ", "ь", "ʹ", "Э", "È", "э", "è",
	"Ә", "A̋", "ә", "a̋", "Ӛ", "À", "ӛ", "à", "Ю", "Û", "ю", "û",
	"Ю̄", "Ů", "ю̄", "ů", "Я", "Â", "я", "â", "Ѣ", "Ě", "ѣ", "ě",
	"Ѫ", "Ǎ", "ѫ", "ǎ", "Ѳ", "F̀", "ѳ", "f̀", "Ѵ", "Ỳ", "ѵ", "ỳ",
	"Ӏ", "‡", "ӏ", "‡", "ˮ", "¨",
	"ӏ", "‡",
}

type cyrillicTable struct {
	letters map[string]string
	longest int
}

var iso9 = lazy[cyrillicTable]{build: func() cyrillicTable {
	t := cyrillicTable{letters: map[string]string{}}
	for i := 0; i < len(iso9Pairs); i += 2 {
		t.letters[iso9Pairs[i]] = iso9Pairs[i+1]
		t.longest = max(t.longest, utf8.RuneCountInString(iso9Pairs[i]))
	}
	return t
}}

// bgnPCGN is the BGN/PCGN 1947 system for Russian, in lowercase, from
// https://assets.publishing.service.gov.uk/media/636cd2828fa8f5357a0c652c/ROMANIZATION_OF_RUSSIAN_2022_final.pdf.
// Its notes 1 and 2 write е and ё as ye and yë at the start of a word, after a vowel and after й, ъ, ь. Its note 3,
// middle dots for sequences of names that are not Russian, is optional and is not applied: its own table writes
// Якутск as Yakutsk, not Yakut·sk.
var bgnPCGN = lazy[map[rune]string]{build: func() map[rune]string {
	return map[rune]string{
		'а': "a", 'б': "b", 'в': "v", 'г': "g", 'д': "d", 'е': "e", 'ё': "ë", 'ж': "zh", 'з': "z", 'и': "i", 'й': "y",
		'к': "k", 'л': "l", 'м': "m", 'н': "n", 'о': "o", 'п': "p", 'р': "r", 'с': "s", 'т': "t", 'у': "u", 'ф': "f",
		'х': "kh", 'ц': "ts", 'ч': "ch", 'ш': "sh", 'щ': "shch", 'ъ': "”", 'ы': "y", 'ь': "’", 'э': "e", 'ю': "yu",
		'я': "ya",
	}
}}

func isRussianVowel(r rune) bool {
	return strings.ContainsRune("аеёиоуыэюя", unicode.ToLower(r))
}

func isCyrillic(r rune) bool { return unicode.Is(unicode.Cyrillic, r) }

func bgnRussian(run []rune, i int) (string, bool) {
	r := unicode.ToLower(run[i])
	s, ok := bgnPCGN.get()[r]
	if !ok {
		return "", false
	}
	if r == 'е' || r == 'ё' {
		if i == 0 {
			return "y" + s, true
		}
		prev := unicode.ToLower(run[i-1])
		if isRussianVowel(prev) || prev == 'й' || prev == 'ъ' || prev == 'ь' {
			return "y" + s, true
		}
	}
	return s, true
}

func romanizeCyrillic(bgn bool, run []rune) string {
	var b strings.Builder
	iso9 := iso9.get()
	for i := 0; i < len(run); {
		n, s := 1, ""
		if bgn {
			if t, ok := bgnRussian(run, i); ok {
				s = t
			}
		}
		if s == "" {
			n = 0
			for k := min(iso9.longest, len(run)-i); k >= 1; k-- {
				if t, ok := iso9.letters[string(run[i:i+k])]; ok {
					n, s = k, t
					break
				}
			}
			if n == 0 {
				b.WriteRune(run[i])
				i++
				continue
			}
		}
		if bgn && unicode.IsUpper(run[i]) {
			s = capitalize(s, allCaps(run, i))
		}
		b.WriteString(s)
		i += n
	}
	return b.String()
}

func allCaps(run []rune, i int) bool {
	if i+1 < len(run) && unicode.IsLetter(run[i+1]) {
		return unicode.IsUpper(run[i+1])
	}
	return i > 0 && unicode.IsUpper(run[i-1])
}

func capitalize(s string, all bool) string {
	if all {
		return strings.ToUpper(s)
	}
	for i, r := range s {
		if unicode.IsLetter(r) {
			return s[:i] + string(unicode.ToUpper(r)) + s[i+utf8.RuneLen(r):]
		}
	}
	return s
}
