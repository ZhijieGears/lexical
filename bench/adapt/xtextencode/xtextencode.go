package xtextencode

import (
	"encoding/base64"
	"errors"
	"unicode/utf8"

	"golang.org/x/text/encoding/htmlindex"

	"github.com/ZhijieGears/lexical/bench/cases"
)

type input struct {
	encoding string
	value    string
}

func Prepare(c map[string]any) any { return input{cases.Param(c, "encoding", ""), cases.Value(c)} }

type repertoireError interface{ Replacement() byte }

// Run encodes with golang.org/x/text v0.44.0, writing ? for a character the encoding lacks as encodeText does.
func Run(in any) any {
	x, _ := in.(input)
	e, err := htmlindex.Get(x.encoding)
	if err != nil {
		panic(err)
	}
	enc := e.NewEncoder()
	var out []byte
	src := []byte(x.value)
	dst := make([]byte, 4*len(src)+16)
	for len(src) > 0 {
		n, k, err := enc.Transform(dst, src, true)
		out = append(out, dst[:n]...)
		src = src[k:]
		var rerr repertoireError
		switch {
		case errors.As(err, &rerr):
			_, size := utf8.DecodeRune(src)
			src = append([]byte{'?'}, src[size:]...)
		case err != nil:
			panic(err)
		}
	}
	return map[string]any{"data": base64.StdEncoding.EncodeToString(out)}
}
