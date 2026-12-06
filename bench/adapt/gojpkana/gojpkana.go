package gojpkana

import (
	"github.com/gojp/kana"

	"github.com/ZhijieGears/lexical/bench/cases"
)

func Prepare(c map[string]any) any { return cases.Value(c) }

func Run(in any) any {
	v, _ := in.(string)
	return map[string]any{"text": kana.KanaToRomaji(v)}
}
