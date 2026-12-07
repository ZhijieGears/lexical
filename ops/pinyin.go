package ops

import (
	"encoding/binary"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/ZhijieGears/lexical/gen"
)

type pinyinStyle int

const (
	styleMarks pinyinStyle = iota
	styleNumbers
	styleNone
	styleInitials
	styleCount
)

func pinyinStyleOf(s gen.PinyinRequestStyle) pinyinStyle {
	switch s {
	case gen.PinyinRequestStyleNumbers:
		return styleNumbers
	case gen.PinyinRequestStyleNone:
		return styleNone
	case gen.PinyinRequestStyleInitials:
		return styleInitials
	case gen.PinyinRequestStyleMarks:
	}
	return styleMarks
}

// The tone marks of Hanyu Pinyin (GB/T 16159-2012, 汉语拼音方案): macron 1,
// acute 2, caron 3, grave 4, none for the neutral tone, written here as 5.
func toneMark(r rune) (int, bool) {
	switch r {
	case 0x0304:
		return 1, true
	case 0x0301:
		return 2, true
	case 0x030C:
		return 3, true
	case 0x0300:
		return 4, true
	}
	return 0, false
}

func syllableStyles(syl string) [styleCount]string {
	var base []rune
	tone := 5
	for _, r := range norm.NFD.String(syl) {
		if t, ok := toneMark(r); ok {
			tone = t
			continue
		}
		base = append(base, r)
	}
	plain := norm.NFC.String(string(base))
	initial, _ := utf8.DecodeRuneInString(norm.NFD.String(plain))
	return [styleCount]string{syl, plain + strconv.Itoa(tone), plain, string(initial)}
}

type Pinyin struct {
	syllables [][styleCount]string
	index     map[string]uint16
	chars     map[rune]uint32
	readings  []uint16
	phrases   *Lexicon
}

func (p *Pinyin) syllable(s string) uint16 {
	if i, ok := p.index[s]; ok {
		return i
	}
	i := uint16(len(p.syllables)) //nolint:gosec // Hanyu Pinyin has about 1600 toned syllables
	p.syllables = append(p.syllables, syllableStyles(s))
	p.index[s] = i
	return i
}

// NewPinyin takes the readings of each character and the reading of each phrase, a word of two or more characters.
func NewPinyin(chars map[rune][]string, phrases map[string]string) *Pinyin {
	p := &Pinyin{index: map[string]uint16{}, chars: make(map[rune]uint32, len(chars))}
	for r, rs := range chars {
		at := uint32(len(p.readings))<<8 | uint32(len(rs)&0xFF) //nolint:gosec // fewer than 2^24 readings, a character has fewer than 256
		for _, s := range rs {
			p.readings = append(p.readings, p.syllable(s))
		}
		p.chars[r] = at
	}
	encoded := make(map[string]string, len(phrases))
	for k, v := range phrases {
		var b []byte
		for _, s := range strings.Fields(v) {
			b = binary.LittleEndian.AppendUint16(b, p.syllable(s))
		}
		encoded[k] = string(b)
	}
	p.phrases = NewLexicon(encoded)
	return p
}

func (p *Pinyin) readingsOf(r rune) ([]uint16, bool) {
	at, ok := p.chars[r]
	if !ok {
		return nil, false
	}
	from := at >> 8
	return p.readings[from : from+at&0xFF], true
}

const (
	afterNothing = iota
	afterSyllable
	afterText
)

type PinyinOptions struct {
	Style     gen.PinyinRequestStyle
	Separator string
}

func (p *Pinyin) Convert(o PinyinOptions, s string) gen.PinyinResult {
	style := pinyinStyleOf(o.Style)
	out := gen.PinyinResult{Syllables: []gen.PinyinSyllable{}}
	var text strings.Builder
	last := afterNothing
	add := func(char string, chosen uint16, readings []uint16) {
		styled := p.syllables[chosen][style]
		if last == afterSyllable || last == afterText && !endsWithSpace(text.String()) {
			text.WriteString(o.Separator)
		}
		text.WriteString(styled)
		last = afterSyllable
		rs := make([]string, 0, len(readings))
		for _, r := range readings {
			if s := p.syllables[r][style]; !slices.Contains(rs, s) {
				rs = append(rs, s)
			}
		}
		out.Syllables = append(out.Syllables, gen.PinyinSyllable{Char: char, Pinyin: styled, Readings: rs})
	}
	for i := 0; i < len(s); {
		if n, v, ok := p.phrases.match(s[i:]); ok {
			k := 0
			for _, c := range s[i : i+n] {
				rs, _ := p.readingsOf(c)
				add(string(c), uint16(v[k])|uint16(v[k+1])<<8, rs)
				k += 2
			}
			i += n
			continue
		}
		r, n := utf8.DecodeRuneInString(s[i:])
		if rs, ok := p.readingsOf(r); ok {
			add(s[i:i+n], rs[0], rs)
			i += n
			continue
		}
		j := i + n
		for j < len(s) {
			r, m := utf8.DecodeRuneInString(s[j:])
			if _, ok := p.chars[r]; ok {
				break
			}
			j += m
		}
		run := s[i:j]
		if last == afterSyllable && !startsWithSpace(run) {
			text.WriteString(o.Separator)
		}
		text.WriteString(run)
		last = afterText
		i = j
	}
	out.Text = text.String()
	return out
}

func startsWithSpace(s string) bool {
	r, _ := utf8.DecodeRuneInString(s)
	return unicode.IsSpace(r)
}

func endsWithSpace(s string) bool {
	r, _ := utf8.DecodeLastRuneInString(s)
	return unicode.IsSpace(r)
}
