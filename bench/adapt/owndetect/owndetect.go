package owndetect

import (
	"context"

	"github.com/ZhijieGears/lexical/gen"

	"github.com/ZhijieGears/lexical/bench/adapt/owngear"
	"github.com/ZhijieGears/lexical/bench/cases"
)

func Prepare(c map[string]any) any {
	return &gen.DetectLanguageRequest{Values: []string{cases.Value(c)}}
}

func Run(in any) any {
	req, _ := in.(*gen.DetectLanguageRequest)
	out, err := owngear.Gear().DetectLanguage(context.Background(), req)
	if err != nil {
		panic(err)
	}
	return out.Results[0]
}
