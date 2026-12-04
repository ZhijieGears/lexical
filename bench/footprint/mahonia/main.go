package main

import (
	"github.com/axgle/mahonia"

	"github.com/ZhijieGears/lexical/bench/footprint/measure"
)

func main() {
	names := []string{"gb18030", "gbk", "big5", "shift_jis", "euc-jp", "iso-2022-jp", "euc-kr"}
	measure.Run(func(v string) {
		for _, name := range names {
			if d := mahonia.NewDecoder(name); d != nil {
				d.ConvertString(v)
			}
			if e := mahonia.NewEncoder(name); e != nil {
				e.ConvertString(v)
			}
		}
	}, nil)
}
