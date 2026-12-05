package compare

import (
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/araddon/dateparse"
	dps "github.com/markusmobius/go-dateparser"
	"github.com/markusmobius/go-dateparser/date"
	"golang.org/x/text/language"

	"github.com/ZhijieGears/lexical/data"
	"github.com/ZhijieGears/lexical/ops"
)

var Dates = sync.OnceValue(func() *ops.Dates { return data.DatesOf(slices.Collect(maps.Values(packs("dates")))...) })

func dateReference(c map[string]any) time.Time {
	t, err := time.Parse(time.DateOnly, param(c, "reference", ""))
	if err != nil {
		panic(err)
	}
	return t
}

const notADate = "null"

func ownDate(c map[string]any, v string) string {
	r := Dates().Normalize(ops.DateOptions{Language: param(c, "language", ""), Reference: dateReference(c)}, v)
	if d, ok := r.Date.Get(); ok {
		return d
	}
	return notADate
}

func goDateparser(c map[string]any, v string) string {
	base, _, region := language.Make(param(c, "language", "")).Raw()
	cfg := &dps.Configuration{
		Languages: []string{base.String()}, CurrentTime: dateReference(c), RequiredParts: []string{"year"},
	}
	if region.String() != "ZZ" {
		cfg.Region = region.String()
	}
	d, err := dps.Parse(cfg, v)
	if err != nil || d.IsZero() {
		return notADate
	}
	switch d.Period {
	case date.Year:
		return fmt.Sprintf("%04d", d.Time.Year())
	case date.Month:
		return d.Time.Format("2006-01")
	case date.Day, date.Hour, date.Minute, date.Second:
		return d.Time.Format(time.DateOnly)
	case date.None:
		return notADate
	}
	return notADate
}

func araddonDateparse(c map[string]any, v string) string {
	base, _, region := language.Make(param(c, "language", "")).Raw()
	us := base.String() == "en" && (region.String() == "US" || region.String() == "ZZ")
	t, err := dateparse.ParseIn(v, time.UTC, dateparse.PreferMonthFirst(us))
	if err != nil {
		return notADate
	}
	return t.Format(time.DateOnly)
}
