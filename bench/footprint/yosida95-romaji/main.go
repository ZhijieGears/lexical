package main

import (
	"github.com/yosida95/romaji"

	"github.com/ZhijieGears/lexical/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) { _ = romaji.FromKanaHepburn(v) }, nil)
}
