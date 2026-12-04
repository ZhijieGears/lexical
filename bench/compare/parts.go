package compare

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ktnyt/go-moji"
	"github.com/rusq/gomojimoji"
	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/width"

	"github.com/ZhijieGears/lexical/gen"
	"github.com/ZhijieGears/lexical/ops"
)

type Candidate struct {
	Name      string
	Run       func(c map[string]any, v string) string
	Footprint string
}

const Own = "自己写"

type Part struct {
	Name       string
	File       string
	Cases      func(c map[string]any) bool
	Candidates []Candidate
}

func param[T any](c map[string]any, k string, def T) T {
	p, _ := c["params"].(map[string]any)
	if v, ok := p[k].(T); ok {
		return v
	}
	return def
}

func options(c map[string]any) ops.NormalizeOptions {
	return ops.NormalizeOptions{
		Width:      gen.NormalizeRequestWidth(param(c, "width", "standard")),
		Digits:     param(c, "digits", true),
		Whitespace: param(c, "whitespace", true),
		Form:       gen.NormalizeRequestForm(param(c, "form", "NFC")),
	}
}

func normalize(c map[string]any, v string) string { return ops.Normalize(options(c), v).Text }

func widthThen(fold func(all bool, v string) string) func(c map[string]any, v string) string {
	return func(c map[string]any, v string) string {
		o := options(c)
		if o.Width != gen.NormalizeRequestWidthNone {
			v = fold(o.Width == gen.NormalizeRequestWidthAll, v)
		}
		o.Width = gen.NormalizeRequestWidthNone
		return ops.Normalize(o, v).Text
	}
}

func standardWidth(r rune) bool {
	return r >= 0xFF10 && r <= 0xFF19 || r >= 0xFF21 && r <= 0xFF3A || r >= 0xFF41 && r <= 0xFF5A ||
		r >= 0xFF61 && r <= 0xFFDC || r >= 0xFFE8 && r <= 0xFFEE
}

var standardFold = runes.If(runes.Predicate(standardWidth), width.Fold, nil)

func xtextWidth(all bool, v string) string {
	if all {
		return width.Fold.String(v)
	}
	s, _, _ := transform.String(standardFold, v)
	return s
}

func mojiWidth(all bool, v string) string {
	return moji.Convert(moji.Convert(v, moji.ZE, moji.HE), moji.HK, moji.ZK)
}

func mojimojiWidth(all bool, v string) string {
	return gomojimoji.HanToZen(gomojimoji.ZenToHan(v, gomojimoji.Kana(false)), gomojimoji.ASCII(false), gomojimoji.Digits(false))
}

func hasWidthForm(c map[string]any) bool {
	return strings.ContainsFunc(str(c["value"]), func(r rune) bool { return r == 0x3000 || r >= 0xFF01 && r <= 0xFFEE })
}

func not(f func(map[string]any) bool) func(map[string]any) bool {
	return func(c map[string]any) bool { return !f(c) }
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

var Parts = []Part{
	{"全角与半角", "normalize-text.json", hasWidthForm, []Candidate{
		{Own, normalize, "own"},
		{"golang.org/x/text width", widthThen(xtextWidth), "xtext-width"},
		{"ktnyt/go-moji", widthThen(mojiWidth), "go-moji"},
		{"rusq/gomojimoji", widthThen(mojimojiWidth), "gomojimoji"},
	}},
	{"数字与空白", "normalize-text.json", not(hasWidthForm), []Candidate{
		{Own, normalize, "own"},
	}},
}

func BenchPart(name string) string { return strings.ReplaceAll(name, " ", "_") }

func Find(names []string) ([]Part, error) {
	if len(names) == 0 {
		return Parts, nil
	}
	var out []Part
	for _, n := range names {
		i := slices.IndexFunc(Parts, func(p Part) bool { return p.Name == n })
		if i < 0 {
			return nil, fmt.Errorf("no part named %q", n)
		}
		out = append(out, Parts[i])
	}
	return out, nil
}
