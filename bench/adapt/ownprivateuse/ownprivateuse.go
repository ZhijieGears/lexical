package ownprivateuse

import (
	"context"

	"github.com/ZhijieGears/lexical/gen"

	"github.com/ZhijieGears/lexical/bench/adapt/owngear"
	"github.com/ZhijieGears/lexical/bench/cases"
)

func Prepare(c map[string]any) any {
	return &gen.PrivateUseRequest{Values: []string{cases.Value(c)}, Mapping: gen.PrivateUseRequestMapping(cases.Param(c, "mapping", ""))}
}

func Run(in any) any {
	req, _ := in.(*gen.PrivateUseRequest)
	out, err := owngear.Gear().MapPrivateUse(context.Background(), req)
	if err != nil {
		panic(err)
	}
	return out.Results[0]
}
