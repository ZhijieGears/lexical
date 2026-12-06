package ownromanize

import (
	"context"

	"github.com/ZhijieGears/lexical/gen"

	"github.com/ZhijieGears/lexical/bench/adapt/owngear"
	"github.com/ZhijieGears/lexical/bench/cases"
)

func Prepare(c map[string]any) any {
	return &gen.RomanizeRequest{
		Values:   []string{cases.Value(c)},
		Japanese: gen.NewOptRomanizeRequestJapanese(gen.RomanizeRequestJapanese(cases.Param(c, "japanese", "hepburn"))),
		Korean:   gen.NewOptRomanizeRequestKorean(gen.RomanizeRequestKorean(cases.Param(c, "korean", "revised"))),
		Cyrillic: gen.NewOptRomanizeRequestCyrillic(gen.RomanizeRequestCyrillic(cases.Param(c, "cyrillic", "iso9"))),
	}
}

func Run(in any) any {
	req, _ := in.(*gen.RomanizeRequest)
	out, err := owngear.Gear().Romanize(context.Background(), req)
	if err != nil {
		panic(err)
	}
	return out.Results[0]
}
