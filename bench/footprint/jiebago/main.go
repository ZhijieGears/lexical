package main

import (
	"github.com/wangbin/jiebago"
	"github.com/wangbin/jiebago/posseg"

	"github.com/ZhijieGears/lexical/bench/footprint/measure"
)

func main() {
	var s jiebago.Segmenter
	var p posseg.Segmenter
	if err := s.LoadDictionary("../data/jieba/sources/dict.txt"); err != nil {
		panic(err)
	}
	if err := p.LoadDictionary("../data/jieba/sources/dict.txt"); err != nil {
		panic(err)
	}
	measure.Run(func(v string) {
		for range s.Cut(v, true) {
		}
		for range p.Cut(v, true) {
		}
	}, nil)
}
