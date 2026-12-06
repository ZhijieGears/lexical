package mahoniaencode

import (
	"encoding/base64"

	"github.com/axgle/mahonia"

	"github.com/ZhijieGears/lexical/bench/cases"
)

type input struct {
	encoding string
	value    string
}

func Prepare(c map[string]any) any { return input{cases.Param(c, "encoding", ""), cases.Value(c)} }

func Run(in any) any {
	x, _ := in.(input)
	e := mahonia.NewEncoder(x.encoding)
	if e == nil {
		panic("mahonia has no encoder for " + x.encoding)
	}
	return map[string]any{"data": base64.StdEncoding.EncodeToString([]byte(e.ConvertString(x.value)))}
}
