package main

import (
	"github.com/goark/krconv"

	"github.com/ZhijieGears/lexical/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) { _ = krconv.Convert(v) }, nil)
}
