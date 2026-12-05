package main

import (
	"github.com/yanyiwu/gojieba"

	"github.com/ZhijieGears/lexical/bench/footprint/measure"
)

func main() {
	j := gojieba.NewJieba()
	measure.Run(func(v string) {
		j.Cut(v, true)
		j.Tag(v)
	}, nil)
}
