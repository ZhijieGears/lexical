package main

import (
	"github.com/ktnyt/go-moji"

	"github.com/ZhijieGears/lexical/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) { _ = moji.Convert(moji.Convert(v, moji.ZE, moji.HE), moji.HK, moji.ZK) }, nil)
}
