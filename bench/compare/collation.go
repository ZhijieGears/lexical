package compare

import (
	"encoding/json"
	"maps"
	"slices"
	"sync"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"

	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/lexical/data"
	"github.com/ZhijieGears/lexical/gen"
	"github.com/ZhijieGears/lexical/ops"
)

var SortLanguages = []string{"cs", "de", "en", "es", "fi", "fr", "ja", "sv", "tr", "und", "zh", "zh-Hant", "zh-u-co-stroke"}

var Collation = sync.OnceValue(func() *ops.Collation {
	ps := packs("collation")
	common := ps[datapack.CommonUnit]
	delete(ps, datapack.CommonUnit)
	c, err := data.CollationOf(common, slices.Collect(maps.Values(ps))...)
	if err != nil {
		panic(err)
	}
	return c
})

func SortOptions(c map[string]any) ops.SortOptions {
	return ops.SortOptions{
		Language: param(c, "language", ""),
		Numeric:  param(c, "numeric", false),
		Strength: gen.SortRequestStrength(param(c, "strength", "tertiary")),
	}
}

func values(c map[string]any) []string {
	var out []string
	list, _ := c["value"].([]any)
	for _, v := range list {
		out = append(out, str(v))
	}
	return out
}

func orderJSON(order []int) string {
	b, err := json.Marshal(order)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func ownSort(c map[string]any, _ string) string {
	r, err := Collation().Sort(SortOptions(c), values(c))
	if err != nil {
		panic(err)
	}
	return orderJSON(r.Order)
}

// XTextSort sorts with golang.org/x/text v0.44.0 collate; it has no strength setting, so primary ignores case and
// diacritics and secondary ignores case.
func XTextSort(o ops.SortOptions, values []string) []int {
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
	return order
}

var sortCandidates = []Candidate{
	{Own, ownSort, "own"},
	{"golang.org/x/text collate", xtextSort, "xtext-collate"},
}

func thousand(c map[string]any) bool { return len(values(c)) == 1000 }

func shortList(c map[string]any) bool { return !thousand(c) }

func xtextSort(c map[string]any, _ string) string {
	return orderJSON(XTextSort(SortOptions(c), values(c)))
}
