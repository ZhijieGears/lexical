package xtextwidth

import (
	"maps"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/width"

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

func standardWidth(r rune) bool {
	return r >= 0xFF10 && r <= 0xFF19 || r >= 0xFF21 && r <= 0xFF3A || r >= 0xFF41 && r <= 0xFF5A ||
		r >= 0xFF61 && r <= 0xFFDC || r >= 0xFFE8 && r <= 0xFFEE
}

// fold with golang.org/x/text v0.44.0 width: Fold on every character for width all, on the letters, digits,
// half-width katakana and Hangul and symbols that normalizeText's standard folds otherwise (the contract).
func fold(all bool, v string) string {
	if all {
		return width.Fold.String(v)
	}
	s, _, _ := transform.String(runes.If(runes.Predicate(standardWidth), width.Fold, nil), v)
	return s
}
