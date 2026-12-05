package data

import "github.com/ZhijieGears/gearkit/go/datapack/build"

var Recipes = map[string]build.Recipe{
	"collation": collationPackage,
	"dates":     datesPackage,
	"jieba":     jiebaPackage,
	"lingua":    linguaPackage,
	"ipadic":    ipadicPackage,
	"opencc":    opencc,
	"pinyin":    pinyinPackage,
}
