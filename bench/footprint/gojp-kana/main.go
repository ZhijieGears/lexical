package main

import (
	gojpkana "github.com/gojp/kana"

	"github.com/ZhijieGears/lexical/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) { _ = gojpkana.KanaToRomaji(v) }, nil)
}
