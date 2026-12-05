package main

import (
	"github.com/essentialkaos/translit/v3"

	"github.com/ZhijieGears/lexical/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) { _ = translit.ISO9A(v); _ = translit.BGN(v) }, nil)
}
