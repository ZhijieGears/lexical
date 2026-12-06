package gopinyin

import (
	"strings"
	"unicode"
	"unicode/utf8"

	pinyin "github.com/mozillazg/go-pinyin"

	"github.com/ZhijieGears/lexical/bench/cases"
)

var styles = map[string]int{"marks": pinyin.Tone, "numbers": pinyin.Tone3, "none": pinyin.Normal, "initials": pinyin.FirstLetter}

type input struct {
	args      pinyin.Args
	separator string
	value     string
}

func Prepare(c map[string]any) any {
	a := pinyin.NewArgs()
	a.Style = styles[cases.Param(c, "style", "marks")]
	return input{a, cases.Param(c, "separator", " "), cases.Value(c)}
}

// Run writes the first reading of each character, separated as toPinyin separates syllables.
func Run(in any) any {
	x, _ := in.(input)
	var b strings.Builder
	last := 0
	v := x.value
	for i := 0; i < len(v); {
		r, n := utf8.DecodeRuneInString(v[i:])
		if p := pinyin.SinglePinyin(r, x.args); len(p) > 0 {
			prev, _ := utf8.DecodeLastRuneInString(b.String())
			if last == 1 || last == 2 && !unicode.IsSpace(prev) {
				b.WriteString(x.separator)
			}
			b.WriteString(p[0])
			last = 1
			i += n
			continue
		}
		if last == 1 && !unicode.IsSpace(r) {
			b.WriteString(x.separator)
		}
		b.WriteString(v[i : i+n])
		last = 2
		i += n
	}
	return map[string]any{"text": b.String()}
}
