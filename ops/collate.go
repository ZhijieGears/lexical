package ops

import (
	"slices"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"github.com/ZhijieGears/lexical/gen"
)

type SortOptions struct {
	Language string
	Numeric  bool
	Strength gen.SortRequestStrength
}

func Sort(o SortOptions, values []string) gen.SortResult {
	var opts []collate.Option
	if o.Numeric {
		opts = append(opts, collate.Numeric)
	}
	switch o.Strength {
	case gen.SortRequestStrengthPrimary:
		opts = append(opts, collate.IgnoreCase, collate.IgnoreDiacritics)
	case gen.SortRequestStrengthSecondary:
		opts = append(opts, collate.IgnoreCase)
	case gen.SortRequestStrengthTertiary:
	}
	c := collate.New(language.Make(o.Language), opts...)
	var buf collate.Buffer
	keys := make([][]byte, len(values))
	for i, v := range values {
		keys[i] = c.KeyFromString(&buf, v)
	}
	order := make([]int, len(values))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return slices.Compare(keys[a], keys[b]) })
	return gen.SortResult{Order: order}
}
