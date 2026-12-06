package ownsort

import (
	"context"

	"github.com/ZhijieGears/lexical/gen"

	"github.com/ZhijieGears/lexical/bench/adapt/owngear"
	"github.com/ZhijieGears/lexical/bench/cases"
)

func Prepare(c map[string]any) any {
	r, _ := c["request"].(map[string]any)
	lang, _ := r["language"].(string)
	req := &gen.SortRequest{Language: lang, Values: cases.SortValues(c)}
	if n, ok := r["numeric"].(bool); ok {
		req.Numeric = gen.NewOptBool(n)
	}
	if s, ok := r["strength"].(string); ok {
		req.Strength = gen.NewOptSortRequestStrength(gen.SortRequestStrength(s))
	}
	return req
}

func Run(in any) any {
	req, _ := in.(*gen.SortRequest)
	out, err := owngear.Gear().SortTexts(context.Background(), req)
	if err != nil {
		panic(err)
	}
	return out
}
