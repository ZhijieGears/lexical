package longbridge

import (
	"sync"

	opencc "github.com/longbridgeapp/opencc"

	"github.com/ZhijieGears/lexical/bench/cases"
)

type converter interface{ Convert(string) (string, error) }

type input struct {
	converter converter
	value     string
}

var (
	mu   sync.Mutex
	made = map[string]converter{}
)

func Prepare(c map[string]any) any {
	name := cases.Param(c, "conversion", "")
	mu.Lock()
	defer mu.Unlock()
	cc, ok := made[name]
	if !ok {
		if n, err := opencc.New(name); err == nil {
			cc = n
		}
		made[name] = cc
	}
	return input{cc, cases.Value(c)}
}

func Run(in any) any {
	x, _ := in.(input)
	if x.converter == nil {
		return map[string]any{"text": nil}
	}
	out, err := x.converter.Convert(x.value)
	if err != nil {
		return map[string]any{"text": nil}
	}
	return map[string]any{"text": out}
}
