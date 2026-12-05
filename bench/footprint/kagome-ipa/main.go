package main

import (
	"github.com/ikawaha/kagome-dict/ipa"
	"github.com/ikawaha/kagome/v2/tokenizer"

	"github.com/ZhijieGears/lexical/bench/footprint/measure"
)

func main() {
	t, err := tokenizer.New(ipa.Dict(), tokenizer.OmitBosEos())
	if err != nil {
		panic(err)
	}
	measure.Run(func(v string) {
		for _, k := range t.Tokenize(v) {
			_ = k.POS()
		}
	}, nil)
}
