package xtextcollate

import (
	"slices"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"github.com/ZhijieGears/lexical/bench/cases"
)

type input struct {
	collator *collate.Collator
	values   []string
}

// Prepare builds the golang.org/x/text v0.44.0 collator; it has no strength setting, so primary ignores case and
// diacritics and secondary ignores case.
func Prepare(c map[string]any) any {
	r, _ := c["request"].(map[string]any)
	var opts []collate.Option
	if n, _ := r["numeric"].(bool); n {
		opts = append(opts, collate.Numeric)
	}
	switch r["strength"] {
	case "primary":
		opts = append(opts, collate.IgnoreCase, collate.IgnoreDiacritics)
	case "secondary":
		opts = append(opts, collate.IgnoreCase)
	}
	tag, _ := r["language"].(string)
	return input{collate.New(language.Make(tag), opts...), cases.SortValues(c)}
}

func Run(in any) any {
	x, _ := in.(input)
	var buf collate.Buffer
	keys := make([][]byte, len(x.values))
	for i, v := range x.values {
		keys[i] = x.collator.KeyFromString(&buf, v)
	}
	order := make([]int, len(x.values))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return slices.Compare(keys[a], keys[b]) })
	return map[string]any{"order": order}
}
