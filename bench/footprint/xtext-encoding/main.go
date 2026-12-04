package main

import (
	"golang.org/x/text/encoding/htmlindex"

	"github.com/ZhijieGears/lexical/gen"

	"github.com/ZhijieGears/lexical/bench/footprint/measure"
)

func main() {
	encodings := gen.Encoding("").AllValues()
	measure.Run(func(v string) {
		for _, name := range encodings {
			e, _ := htmlindex.Get(string(name))
			_, _ = e.NewDecoder().String(v)
			_, _ = e.NewEncoder().String(v)
		}
	}, nil)
}
