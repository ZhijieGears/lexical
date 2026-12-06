package ownnormalize

import (
	"context"

	"github.com/ZhijieGears/lexical/gen"

	"github.com/ZhijieGears/lexical/bench/adapt/owngear"
	"github.com/ZhijieGears/lexical/bench/cases"
)

func Prepare(c map[string]any) any {
	return &gen.NormalizeRequest{
		Values: []string{cases.Value(c)}, Width: gen.NewOptNormalizeRequestWidth(gen.NormalizeRequestWidth(cases.Param(c, "width", "standard"))),
		Digits: gen.NewOptBool(cases.Param(c, "digits", true)), Whitespace: gen.NewOptBool(cases.Param(c, "whitespace", true)),
		Form: gen.NewOptNormalizeRequestForm(gen.NormalizeRequestForm(cases.Param(c, "form", "NFC"))),
	}
}

func Run(in any) any {
	req, _ := in.(*gen.NormalizeRequest)
	out, err := owngear.Gear().NormalizeText(context.Background(), req)
	if err != nil {
		panic(err)
	}
	return out.Results[0]
}
