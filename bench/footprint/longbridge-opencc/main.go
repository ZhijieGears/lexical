package main

import (
	opencc "github.com/longbridgeapp/opencc"

	"github.com/ZhijieGears/lexical/bench/footprint/measure"
)

func main() {
	var cs []*opencc.OpenCC
	for _, name := range []string{"s2t", "t2s", "s2tw", "tw2s", "s2twp", "tw2sp", "s2hk", "hk2s", "s2hkp", "hk2sp", "t2tw", "tw2t", "t2hk", "hk2t", "t2jp", "jp2t"} {
		if c, err := opencc.New(name); err == nil {
			cs = append(cs, c)
		}
	}
	measure.Run(func(v string) {
		for _, c := range cs {
			_, _ = c.Convert(v)
		}
	}, nil)
}
