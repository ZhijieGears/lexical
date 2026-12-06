package data

import (
	"regexp"
	"sync"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"
)

// Recipes are the tables (launchpad docs/platform/gears.md section 3.3): a table whose whole content fits in 8 MB
// is one package, read where it is mapped (collation, dates, opencc, pinyin); the larger ones are split by language,
// the dictionaries of one language into that language's package (jieba, ipadic) and the language models into one
// package per language (lingua).
func Recipes() map[string]build.Recipe {
	return map[string]build.Recipe{
		"collation": collationPackage,
		"dates":     datesPackage,
		"jieba":     oneLanguage("zh", jiebaPackage),
		"lingua":    linguaPackages(),
		"ipadic":    oneLanguage("ja", ipadicPackage),
		"opencc":    opencc,
		"pinyin":    pinyinPackage,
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
