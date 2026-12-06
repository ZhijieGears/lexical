package dateparse

import (
	"time"

	"github.com/araddon/dateparse"
	"golang.org/x/text/language"

	"github.com/ZhijieGears/lexical/bench/cases"
)

type input struct {
	monthFirst bool
	value      string
}

// Prepare reads month first for en-US alone, as CLDR 48.0 writes numeric en-US dates.
func Prepare(c map[string]any) any {
	base, _, region := language.Make(cases.Param(c, "language", "")).Raw()
	return input{base.String() == "en" && (region.String() == "US" || region.String() == "ZZ"), cases.Value(c)}
}

func Run(in any) any {
	x, _ := in.(input)
	t, err := dateparse.ParseIn(x.value, time.UTC, dateparse.PreferMonthFirst(x.monthFirst))
	if err != nil {
		return map[string]any{}
	}
	return map[string]any{"date": t.Format(time.DateOnly)}
}
