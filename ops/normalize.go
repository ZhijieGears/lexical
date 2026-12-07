package ops

import (
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/ZhijieGears/lexical/gen"
)

type NormalizeOptions struct {
	Width      gen.NormalizeRequestWidth
	Digits     bool
	Whitespace bool
	Form       gen.NormalizeRequestForm
}

// The normal forms of U+FF61 to U+FFEE, from the <narrow> decompositions of UnicodeData.txt (Unicode 15.0);
// 0 marks an unassigned code point.
const halfwidth = "。「」、・ヲァィゥェォャュョッーアイウエオカキクケコサシスセソタチツテトナニヌネノハヒフヘホマミムメモヤユヨラリルレロワン゙゚ㅤㄱㄲㄳㄴㄵㄶㄷㄸㄹㄺㄻㄼㄽㄾㄿㅀㅁㅂㅃㅄㅅㅆㅇㅈㅉㅊㅋㅌㅍㅎ\u0000\u0000\u0000ㅏㅐㅑㅒㅓㅔ\u0000\u0000ㅕㅖㅗㅘㅙㅚ\u0000\u0000ㅛㅜㅝㅞㅟㅠ\u0000\u0000ㅡㅢㅣ\u0000\u0000\u0000¢£¬¯¦¥₩\u0000│←↑→↓■○"

var halfwidthTable = lazy[[]rune]{build: func() []rune { return []rune(halfwidth) }}

func foldWidth(r rune, all bool) rune {
	switch {
	case r < 0x3000:
		return r
	case r == 0x3000:
		if all {
			return ' '
		}
	case r >= 0xFF01 && r <= 0xFF5E:
		if all || r >= 0xFF10 && r <= 0xFF19 || r >= 0xFF21 && r <= 0xFF3A || r >= 0xFF41 && r <= 0xFF5A {
			return r - 0xFEE0
		}
	case r == 0xFF5F || r == 0xFF60:
		if all {
			return r - 0xFF5F + 0x2985
		}
	case r >= 0xFFE0 && r <= 0xFFE6 && !all:
	case r >= 0xFF61 && r <= 0xFFEE:
		if m := halfwidthTable.get()[r-0xFF61]; m != 0 {
			return m
		}
	}
	return r
}

// Unicode assigns the decimal digits (Nd) in contiguous runs of ten, from zero up (Unicode Standard, section 4.6).
func digitValue(r rune) (rune, bool) {
	// equivalent mutant: CONDITIONALS_BOUNDARY, INVERT_LOGICAL: an ASCII digit would map to itself
	if r < 0x80 || !unicode.Is(unicode.Nd, r) {
		return 0, false
	}
	for _, rg := range unicode.Nd.R16 {
		if r >= rune(rg.Lo) && r <= rune(rg.Hi) {
			return (r - rune(rg.Lo)) % 10, true
		}
	}
	u := uint32(r)
	for _, rg := range unicode.Nd.R32 {
		if u >= rg.Lo && u <= rg.Hi {
			return rune((u - rg.Lo) % 10), true
		}
	}
	return 0, false
}

func invisible(r rune) bool {
	return r == 0x00AD || r == 0x200B || r == 0x2060 || r == 0xFEFF
}

func lineBreak(r rune) bool {
	return r == '\n' || r == '\r' || r == 0x85 || r == 0x2028 || r == 0x2029
}

type normalizer struct {
	o       NormalizeOptions
	out     []byte
	last    rune
	lastAt  int
	space   bool
	lines   int
	inLine  bool
	started bool
}

func (n *normalizer) emit(r rune) {
	if (r == 0x3099 || r == 0x309A) && n.o.Width != gen.NormalizeRequestWidthNone && n.last != 0 {
		if c := norm.NFC.String(string([]rune{n.last, r})); utf8.RuneCountInString(c) == 1 {
			n.out = append(n.out[:n.lastAt], c...)
			n.last, _ = utf8.DecodeRuneInString(c)
			return
		}
	}
	if n.o.Whitespace {
		switch {
		case n.lines > 0:
			if n.started {
				n.out = append(n.out, '\n')
				if n.lines > 1 {
					n.out = append(n.out, '\n')
				}
			}
		case n.space && n.inLine:
			n.out = append(n.out, ' ')
		}
		n.lines, n.space, n.inLine, n.started = 0, false, true, true
	}
	n.last, n.lastAt = r, len(n.out)
	n.out = utf8.AppendRune(n.out, r)
}

func Normalize(o NormalizeOptions, v string) gen.TextResult {
	all := o.Width == gen.NormalizeRequestWidthAll
	n := normalizer{o: o, out: make([]byte, 0, len(v))}
	for i := 0; i < len(v); {
		r, size := utf8.DecodeRuneInString(v[i:])
		i += size
		if o.Width != gen.NormalizeRequestWidthNone {
			r = foldWidth(r, all)
		}
		if o.Digits {
			if d, ok := digitValue(r); ok {
				r = '0' + d
			}
		}
		if o.Whitespace {
			switch {
			case lineBreak(r):
				if r == '\r' && i < len(v) && v[i] == '\n' {
					i++
				}
				n.lines++
				n.space, n.inLine, n.last = false, false, 0
				continue
			case r == '\t' || unicode.Is(unicode.White_Space, r):
				n.space, n.last = true, 0
				continue
			case invisible(r):
				continue
			}
		}
		n.emit(r)
	}
	s := string(n.out)
	switch o.Form {
	case gen.NormalizeRequestFormNFC:
		s = norm.NFC.String(s)
	case gen.NormalizeRequestFormNFKC:
		s = norm.NFKC.String(s)
	case gen.NormalizeRequestFormNone:
	}
	return gen.TextResult{Text: s}
}
