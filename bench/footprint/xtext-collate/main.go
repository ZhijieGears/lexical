package main

import (
	"github.com/ZhijieGears/lexical/gen"
	"github.com/ZhijieGears/lexical/ops"

	"github.com/ZhijieGears/lexical/bench/compare"
	"github.com/ZhijieGears/lexical/bench/footprint/measure"
)

func main() {
	measure.Run(nil, func(l []string) {
		for _, lang := range compare.SortLanguages {
			compare.XTextSort(ops.SortOptions{Language: lang, Strength: gen.SortRequestStrengthTertiary}, l)
		}
	})
}
