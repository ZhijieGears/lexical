package compare

import (
	"encoding/base64"
	"errors"
	"unicode/utf8"

	"github.com/axgle/mahonia"
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/htmlindex"

	"github.com/ZhijieGears/lexical/gen"
	"github.com/ZhijieGears/lexical/ops"
)

func encodingOf(c map[string]any) string { return param(c, "encoding", "") }

func raw(v string) []byte {
	b, err := base64.StdEncoding.DecodeString(v)
	if err != nil {
		panic(err)
	}
	return b
}

func ownDecode(c map[string]any, v string) string {
	return ops.Decode(gen.Encoding(encodingOf(c)), raw(v)).Text
}

func ownEncode(c map[string]any, v string) string {
	return base64.StdEncoding.EncodeToString(ops.Encode(gen.Encoding(encodingOf(c)), v).Data)
}

func xtext(c map[string]any) encoding.Encoding {
	e, err := htmlindex.Get(encodingOf(c))
	if err != nil {
		panic(err)
	}
	return e
}

func xtextDecode(c map[string]any, v string) string {
	b, err := xtext(c).NewDecoder().Bytes(raw(v))
	if err != nil {
		panic(err)
	}
	return string(b)
}

type repertoireError interface{ Replacement() byte }

func xtextEncode(c map[string]any, v string) string {
	enc := xtext(c).NewEncoder()
	var out []byte
	src := []byte(v)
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
	return base64.StdEncoding.EncodeToString(out)
}

func mahoniaDecode(c map[string]any, v string) string {
	d := mahonia.NewDecoder(encodingOf(c))
	if d == nil {
		panic("mahonia has no decoder")
	}
	return d.ConvertString(string(raw(v)))
}

func mahoniaEncode(c map[string]any, v string) string {
	e := mahonia.NewEncoder(encodingOf(c))
	if e == nil {
		panic("mahonia has no encoder")
	}
	return base64.StdEncoding.EncodeToString([]byte(e.ConvertString(v)))
}
