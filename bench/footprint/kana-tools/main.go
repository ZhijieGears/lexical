package main

import (
	kanatools "github.com/mochi-co/kana-tools"

	"github.com/ZhijieGears/lexical/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) { _ = kanatools.ToRomaji(v, true) }, nil)
}
