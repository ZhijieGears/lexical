package iuliia

import (
	"github.com/mehanizm/iuliia-go"

	"github.com/ZhijieGears/lexical/bench/cases"
)

type input struct {
	bgn   bool
	value string
}

func Prepare(c map[string]any) any {
	return input{cases.Param(c, "cyrillic", "iso9") == "bgn-pcgn", cases.Value(c)}
}

func Run(in any) any {
	x, _ := in.(input)
	if x.bgn {
		return map[string]any{"text": iuliia.Bgn_pcgn.Translate(x.value)}
	}
	return map[string]any{"text": iuliia.Gost_779.Translate(x.value)}
}
