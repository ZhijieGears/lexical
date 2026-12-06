package ownsegment

import (
	"context"

	"github.com/ZhijieGears/lexical/gen"

	"github.com/ZhijieGears/lexical/bench/adapt/owngear"
	"github.com/ZhijieGears/lexical/bench/cases"
)

func Prepare(c map[string]any) any {
	return &gen.SegmentRequest{
		Values: []string{cases.Value(c)}, Language: cases.Param(c, "language", ""),
		PartOfSpeech: gen.NewOptBool(cases.Param(c, "part_of_speech", false)),
	}
}

func Run(in any) any {
	req, _ := in.(*gen.SegmentRequest)
	out, err := owngear.Gear().SegmentWords(context.Background(), req)
	if err != nil {
		panic(err)
	}
	return out.Results[0]
}
