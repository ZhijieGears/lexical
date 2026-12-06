package whatlanggo

import (
	"github.com/abadojack/whatlanggo"

	"github.com/ZhijieGears/lexical/bench/cases"
)

func Prepare(c map[string]any) any { return cases.Value(c) }

func Run(in any) any {
	v, _ := in.(string)
	info := whatlanggo.Detect(v)
	if info.Lang < 0 {
		return map[string]any{}
	}
	return map[string]any{"language": info.Lang.Iso6391()}
}
