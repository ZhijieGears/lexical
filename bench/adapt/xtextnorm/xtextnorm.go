package xtextnorm

import (
	"maps"

	"golang.org/x/text/unicode/norm"

	"github.com/ZhijieGears/lexical/gen"

	"github.com/ZhijieGears/lexical/bench/adapt/ownnormalize"
	"github.com/ZhijieGears/lexical/bench/cases"
)

type input struct {
	normalize any
	form      string
}

// Prepare runs the other steps of normalizeText with the Gear and the normalization form with golang.org/x/text
// v0.44.0 unicode/norm.
func Prepare(c map[string]any) any {
	plain := maps.Clone(c)
	params, _ := c["params"].(map[string]any)
	p := maps.Clone(params)
	if p == nil {
		p = map[string]any{}
	}
	p["form"] = "none"
	plain["params"] = p
	return input{normalize: ownnormalize.Prepare(plain), form: cases.Param(c, "form", "NFC")}
}

func Run(in any) any {
	x, _ := in.(input)
	r, _ := ownnormalize.Run(x.normalize).(gen.TextResult)
	switch x.form {
	case "NFC":
		r.Text = norm.NFC.String(r.Text)
	case "NFKC":
		r.Text = norm.NFKC.String(r.Text)
	}
	return map[string]any{"text": r.Text}
}
