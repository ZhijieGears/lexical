package ownchinese

import (
	"context"

	"github.com/ZhijieGears/lexical/gen"

	"github.com/ZhijieGears/lexical/bench/adapt/owngear"
	"github.com/ZhijieGears/lexical/bench/cases"
)

func Prepare(c map[string]any) any {
	return &gen.ConvertChineseRequest{
		Values: []string{cases.Value(c)}, Conversion: gen.ConvertChineseRequestConversion(cases.Param(c, "conversion", "")),
		FontSafe: gen.NewOptBool(cases.Param(c, "font_safe", false)),
	}
}

func Run(in any) any {
	req, _ := in.(*gen.ConvertChineseRequest)
	out, err := owngear.Gear().ConvertChinese(context.Background(), req)
	if err != nil {
		panic(err)
	}
	return out.Results[0]
}
