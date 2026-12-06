package main

import (
	"github.com/ZhijieGears/lexical/bench/adapt/owndetect"
	"github.com/ZhijieGears/lexical/bench/footprint/measure"
)

func main() { measure.Run("语言识别", owndetect.Prepare, owndetect.Run) }
