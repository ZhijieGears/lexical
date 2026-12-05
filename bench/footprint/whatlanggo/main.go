package main

import (
	"github.com/abadojack/whatlanggo"

	"github.com/ZhijieGears/lexical/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) { whatlanggo.Detect(v) }, nil)
}
