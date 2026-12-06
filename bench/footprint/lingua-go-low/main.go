package main

import (
	"github.com/ZhijieGears/lexical/bench/adapt/linguagolow"
	"github.com/ZhijieGears/lexical/bench/footprint/measure"
)

func main() { measure.Run("语言识别", linguagolow.Prepare, linguagolow.Run) }
