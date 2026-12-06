package ownpinyin

import (
	"context"

	"github.com/ZhijieGears/lexical/gen"

	"github.com/ZhijieGears/lexical/bench/adapt/owngear"
	"github.com/ZhijieGears/lexical/bench/cases"
)

func Prepare(c map[string]any) any {
	return &gen.PinyinRequest{
		Values: []string{cases.Value(c)}, Style: gen.NewOptPinyinRequestStyle(gen.PinyinRequestStyle(cases.Param(c, "style", "marks"))),
		Separator: gen.NewOptString(cases.Param(c, "separator", " ")),
	}
}

func Run(in any) any {
	req, _ := in.(*gen.PinyinRequest)
	out, err := owngear.Gear().ToPinyin(context.Background(), req)
	if err != nil {
		panic(err)
	}
	return out.Results[0]
}
