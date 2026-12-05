package compare

import (
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	gopinyin "github.com/mozillazg/go-pinyin"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/lexical/data"
	"github.com/ZhijieGears/lexical/gen"
	"github.com/ZhijieGears/lexical/ops"
)

var Pinyin = sync.OnceValue(func() *ops.Pinyin { return data.PinyinOf(packs("pinyin")[datapack.LangUnit+"zh"]) })

func pinyinOptions(c map[string]any) ops.PinyinOptions {
	return ops.PinyinOptions{
		Style:     gen.PinyinRequestStyle(param(c, "style", "marks")),
		Separator: param(c, "separator", " "),
	}
}

func ownPinyin(c map[string]any, v string) string { return Pinyin().Convert(pinyinOptions(c), v).Text }

var goPinyinStyles = map[gen.PinyinRequestStyle]int{
	gen.PinyinRequestStyleMarks:    gopinyin.Tone,
	gen.PinyinRequestStyleNumbers:  gopinyin.Tone3,
	gen.PinyinRequestStyleNone:     gopinyin.Normal,
	gen.PinyinRequestStyleInitials: gopinyin.FirstLetter,
}

func goPinyin(c map[string]any, v string) string {
	o := pinyinOptions(c)
	a := gopinyin.NewArgs()
	a.Style = goPinyinStyles[o.Style]
	var b strings.Builder
	last := 0
	for i := 0; i < len(v); {
		r, n := utf8.DecodeRuneInString(v[i:])
		if p := gopinyin.SinglePinyin(r, a); len(p) > 0 {
			prev, _ := utf8.DecodeLastRuneInString(b.String())
			if last == 1 || last == 2 && !unicode.IsSpace(prev) {
				b.WriteString(o.Separator)
			}
			b.WriteString(p[0])
			last = 1
			i += n
			continue
		}
		if first, _ := utf8.DecodeRuneInString(v[i:]); last == 1 && !unicode.IsSpace(first) {
			b.WriteString(o.Separator)
		}
		b.WriteString(v[i : i+n])
		last = 2
		i += n
	}
	return b.String()
}
