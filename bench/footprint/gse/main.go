package main

import (
	"github.com/go-ego/gse"

	"github.com/ZhijieGears/lexical/bench/footprint/measure"
)

func main() {
	var s gse.Segmenter
	if err := s.LoadDict("../data/jieba/sources/dict.txt"); err != nil {
		panic(err)
	}
	measure.Run(func(v string) {
		s.Cut(v, true)
		s.Pos(v)
	}, nil)
}
