package owndate

import (
	"context"
	"time"

	"github.com/ZhijieGears/lexical/gen"

	"github.com/ZhijieGears/lexical/bench/adapt/owngear"
	"github.com/ZhijieGears/lexical/bench/cases"
)

func Prepare(c map[string]any) any {
	ref, err := time.Parse(time.DateOnly, cases.Param(c, "reference", ""))
	if err != nil {
		panic(err)
	}
	return &gen.DateRequest{Values: []string{cases.Value(c)}, Language: cases.Param(c, "language", ""), Reference: gen.NewOptDate(ref)}
}

func Run(in any) any {
	req, _ := in.(*gen.DateRequest)
	out, err := owngear.Gear().NormalizeDate(context.Background(), req)
	if err != nil {
		panic(err)
	}
	return out.Results[0]
}
