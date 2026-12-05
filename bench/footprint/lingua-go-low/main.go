package main

import (
	"github.com/pemistahl/lingua-go"

	"github.com/ZhijieGears/lexical/bench/footprint/measure"
)

func main() {
	d := lingua.NewLanguageDetectorBuilder().FromAllLanguages().WithPreloadedLanguageModels().WithLowAccuracyMode().Build()
	measure.Run(func(v string) { d.DetectLanguageOf(v) }, nil)
}
