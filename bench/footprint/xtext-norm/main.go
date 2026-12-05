package main

import (
	"golang.org/x/text/unicode/norm"

	"github.com/ZhijieGears/lexical/bench/footprint/measure"
)

func main() { measure.Run(func(v string) { _ = norm.NFKC.String(v) }, nil) }
