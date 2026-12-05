package data

import (
	"regexp"
	"sync"

	"github.com/ZhijieGears/gearkit/go/datapack/build"
)

func Recipes() map[string]build.Recipe {
	return map[string]build.Recipe{
		"collation": collationPackage,
		"dates":     datesPackage,
		"jieba":     jiebaPackage,
		"lingua":    linguaPackage,
		"ipadic":    ipadicPackage,
		"opencc":    opencc,
		"pinyin":    pinyinPackage,
	}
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
