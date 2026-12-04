package main

import (
	gopinyin "github.com/mozillazg/go-pinyin"

	"github.com/ZhijieGears/lexical/bench/footprint/measure"
)

func main() {
	a := gopinyin.NewArgs()
	a.Style = gopinyin.Tone
	measure.Run(func(v string) { _ = gopinyin.Pinyin(v, a) }, nil)
}
