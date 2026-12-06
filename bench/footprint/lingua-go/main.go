package main

import (
	"github.com/ZhijieGears/lexical/bench/adapt/linguago"
	"github.com/ZhijieGears/lexical/bench/footprint/measure"
)

func main() { measure.Run("语言识别", linguago.Prepare, linguago.Run) }
