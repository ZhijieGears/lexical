package main

import (
	"golang.org/x/text/width"

	"github.com/ZhijieGears/lexical/bench/footprint/measure"
)

func main() { measure.Run(func(v string) { _ = width.Fold.String(v) }, nil) }
