package xtextdecode

import (
	"encoding/base64"

	"golang.org/x/text/encoding/htmlindex"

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
	e, err := htmlindex.Get(x.encoding)
	if err != nil {
		panic(err)
	}
	b, err := e.NewDecoder().Bytes(x.data)
	if err != nil {
		panic(err)
	}
	return map[string]any{"text": string(b)}
}
