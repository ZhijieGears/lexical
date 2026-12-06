package main

import (
	"github.com/ZhijieGears/lexical/bench/adapt/whatlanggo"
	"github.com/ZhijieGears/lexical/bench/footprint/measure"
)

func main() { measure.Run("语言识别", whatlanggo.Prepare, whatlanggo.Run) }
