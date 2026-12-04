package main

import (
	"github.com/rusq/gomojimoji"

	"github.com/ZhijieGears/lexical/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) { _ = gomojimoji.HanToZen(gomojimoji.ZenToHan(v)) }, nil)
}
