package yosida95

import (
	"github.com/yosida95/romaji"

	"github.com/ZhijieGears/lexical/gen"
	"github.com/ZhijieGears/lexical/ops"

	"github.com/ZhijieGears/lexical/bench/cases"
)

// Prepare writes the value in katakana: yosida95/romaji v0.0.0-20231016095711-a64b218381e0 FromKanaHepburn reads
// katakana only (its doc comment).
func Prepare(c map[string]any) any {
	return ops.ConvertKana(gen.ConvertKanaRequestToKatakana, cases.Value(c)).Text
}

func Run(in any) any {
	v, _ := in.(string)
	return map[string]any{"text": romaji.FromKanaHepburn(v)}
}
