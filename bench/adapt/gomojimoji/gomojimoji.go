package gomojimoji

import (
	"maps"

	"github.com/rusq/gomojimoji"

	"github.com/ZhijieGears/lexical/gen"

	"github.com/ZhijieGears/lexical/bench/adapt/ownnormalize"
	"github.com/ZhijieGears/lexical/bench/cases"
)

type input struct {
	normalize any
	width     string
	value     string
}

// Prepare folds the width with the library and leaves the other steps of normalizeText (digits, spaces, form) to the
// Gear, so that the part compares the width step alone.
func Prepare(c map[string]any) any {
	plain := maps.Clone(c)
	params, _ := c["params"].(map[string]any)
	p := maps.Clone(params)
	if p == nil {
		p = map[string]any{}
	}
	p["width"] = "none"
	plain["params"] = p
	return input{normalize: ownnormalize.Prepare(plain), width: cases.Param(c, "width", "standard"), value: cases.Value(c)}
}

func Run(in any) any {
	x, _ := in.(input)
	req, _ := x.normalize.(*gen.NormalizeRequest)
	req.Values[0] = x.value
	if x.width != "none" {
		req.Values[0] = fold(x.width == "all", x.value)
	}
	return ownnormalize.Run(req)
}

func fold(_ bool, v string) string {
	return gomojimoji.HanToZen(gomojimoji.ZenToHan(v, gomojimoji.Kana(false)), gomojimoji.ASCII(false), gomojimoji.Digits(false))
}
