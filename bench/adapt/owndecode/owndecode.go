package owndecode

import (
	"context"
	"encoding/base64"

	"github.com/ZhijieGears/lexical/gen"

	"github.com/ZhijieGears/lexical/bench/adapt/owngear"
	"github.com/ZhijieGears/lexical/bench/cases"
)

func Prepare(c map[string]any) any {
	b, err := base64.StdEncoding.DecodeString(cases.Value(c))
	if err != nil {
		panic(err)
	}
	return &gen.DecodeRequest{Values: [][]byte{b}, Encoding: gen.Encoding(cases.Param(c, "encoding", ""))}
}

func Run(in any) any {
	req, _ := in.(*gen.DecodeRequest)
	out, err := owngear.Gear().DecodeText(context.Background(), req)
	if err != nil {
		panic(err)
	}
	return out.Results[0]
}
