package main

import (
	"github.com/ZhijieGears/lexical/gen"
	"github.com/ZhijieGears/lexical/ops"

	"github.com/ZhijieGears/lexical/bench/footprint/measure"
)

func main() {
	o := ops.NormalizeOptions{Width: gen.NormalizeRequestWidthAll, Digits: true, Whitespace: true, Form: gen.NormalizeRequestFormNFKC}
	encodings := gen.Encoding("").AllValues()
	measure.Run(func(v string) {
		ops.Normalize(o, v)
		ops.MapPrivateUse(gen.PrivateUseRequestMappingGb18030, v)
		for _, e := range encodings {
			ops.Decode(e, []byte(v))
			ops.Encode(e, v)
		}
	})
}
