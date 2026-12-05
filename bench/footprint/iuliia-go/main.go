package main

import (
	"github.com/mehanizm/iuliia-go"

	"github.com/ZhijieGears/lexical/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) { _ = iuliia.Gost_779.Translate(v); _ = iuliia.Bgn_pcgn.Translate(v) }, nil)
}
