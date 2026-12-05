package data

import (
	"os"
	"regexp"
	"sync"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"
)

// Recipes are the tables; the ones whose content differs by language are split (launchpad docs/platform/gears.md
// section 3.3): dates and collation by language with a common package, the dictionaries of one language into
// that language's package; lingua stays whole, as language identification tells apart languages a project does
// not otherwise use.
func Recipes() map[string]build.Recipe {
	return map[string]build.Recipe{
		"collation": split(collationPackage, collationUnits(), collationSplit),
		"dates":     split(datesPackage, datesUnits(), datesSplit),
		"jieba":     oneLanguage("zh", jiebaPackage),
		"lingua":    linguaPackage,
		"ipadic":    oneLanguage("ja", ipadicPackage),
		"opencc":    oneLanguage("zh", opencc),
		"pinyin":    oneLanguage("zh", pinyinPackage),
	}
}

// oneLanguage makes the table of one language a split table of that one unit, <table>-lang-<language> (launchpad
// docs/platform/gears.md section 3.3).
func oneLanguage(lang string, r build.Recipe) build.Recipe {
	p := build.Package{License: r.License, Attribution: r.Attribution, Build: r.Build}
	r.License, r.Attribution, r.Build = "", "", nil
	r.Units = []string{datapack.LangUnit + lang}
	r.Unit = func(string) build.Package { return p }
	return r
}

// split makes r a split table (gearkit v0.4.2 build.Recipe.Units): its whole build runs once per sources directory
// and partition gives each unit its rows.
func split(r build.Recipe, units []string, partition func([]datapack.Row) (map[string][]datapack.Row, error)) build.Recipe {
	type built struct {
		meta  datapack.Meta
		units map[string][]datapack.Row
		err   error
	}
	whole := r.Build
	var mu sync.Mutex
	cache := map[string]*built{}
	get := func(sources *os.Root, recorded []datapack.Source) *built {
		mu.Lock()
		defer mu.Unlock()
		if b, ok := cache[sources.Name()]; ok {
			return b
		}
		b := &built{}
		var rows []datapack.Row
		if b.meta, rows, b.err = whole(sources, recorded); b.err == nil {
			b.units, b.err = partition(rows)
		}
		cache[sources.Name()] = b
		return b
	}
	p := build.Package{License: r.License, Attribution: r.Attribution}
	r.License, r.Attribution, r.Build = "", "", nil
	r.Units = units
	r.Unit = func(unit string) build.Package {
		p := p
		p.Build = func(sources *os.Root, recorded []datapack.Source) (datapack.Meta, []datapack.Row, error) {
			b := get(sources, recorded)
			return b.meta, b.units[unit], b.err
		}
		return p
	}
	return r
}

// lazyRegexp is compiled on first use: nothing is built at package init (launchpad docs/platform/performance.md
// section 2).
type lazyRegexp struct {
	expr string
	once sync.Once
	re   *regexp.Regexp
}

func (l *lazyRegexp) get() *regexp.Regexp {
	l.once.Do(func() { l.re = regexp.MustCompile(l.expr) })
	return l.re
}
