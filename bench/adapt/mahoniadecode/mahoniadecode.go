package mahoniadecode

import (
	"encoding/base64"

	"github.com/axgle/mahonia"

	"github.com/ZhijieGears/lexical/bench/cases"
)

type input struct {
	encoding string
	data     []byte
}

func Prepare(c map[string]any) any {
	b, err := base64.StdEncoding.DecodeString(cases.Value(c))
	if err != nil {
		panic(err)
	}
	return input{cases.Param(c, "encoding", ""), b}
}

func Run(in any) any {
	x, _ := in.(input)
	d := mahonia.NewDecoder(x.encoding)
	if d == nil {
		panic("mahonia has no decoder for " + x.encoding)
	}
	return map[string]any{"text": d.ConvertString(string(x.data))}
}
