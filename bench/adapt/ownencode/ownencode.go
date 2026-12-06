package ownencode

import (
	"context"

	"github.com/ZhijieGears/lexical/gen"

	"github.com/ZhijieGears/lexical/bench/adapt/owngear"
	"github.com/ZhijieGears/lexical/bench/cases"
)

func Prepare(c map[string]any) any {
	return &gen.EncodeRequest{Values: []string{cases.Value(c)}, Encoding: gen.Encoding(cases.Param(c, "encoding", ""))}
}

func Run(in any) any {
	req, _ := in.(*gen.EncodeRequest)
	out, err := owngear.Gear().EncodeText(context.Background(), req)
	if err != nil {
		panic(err)
	}
	return out.Results[0]
}
