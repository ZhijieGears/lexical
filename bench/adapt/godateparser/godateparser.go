package godateparser

import (
	"fmt"
	"time"

	dps "github.com/markusmobius/go-dateparser"
	"github.com/markusmobius/go-dateparser/date"
	"golang.org/x/text/language"

	"github.com/ZhijieGears/lexical/bench/cases"
)

type input struct {
	config *dps.Configuration
	value  string
}

func Prepare(c map[string]any) any {
	ref, err := time.Parse(time.DateOnly, cases.Param(c, "reference", ""))
	if err != nil {
		panic(err)
	}
	base, _, region := language.Make(cases.Param(c, "language", "")).Raw()
	cfg := &dps.Configuration{Languages: []string{base.String()}, CurrentTime: ref, RequiredParts: []string{"year"}}
	if region.String() != "ZZ" {
		cfg.Region = region.String()
	}
	return input{cfg, cases.Value(c)}
}

// Run gives the date in ISO 8601 at the precision markusmobius/go-dateparser read, nothing when it read none.
func Run(in any) any {
	x, _ := in.(input)
	d, err := dps.Parse(x.config, x.value)
	if err != nil || d.IsZero() {
		return map[string]any{}
	}
	switch d.Period {
	case date.Year:
		return map[string]any{"date": fmt.Sprintf("%04d", d.Time.Year())}
	case date.Month:
		return map[string]any{"date": d.Time.Format("2006-01")}
	case date.Day, date.Hour, date.Minute, date.Second:
		return map[string]any{"date": d.Time.Format(time.DateOnly)}
	case date.None:
	}
	return map[string]any{}
}
