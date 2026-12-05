package main

import (
	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/lexical"
	"github.com/ZhijieGears/lexical/data"
)

func main() { build.Main(lexical.Manifest, data.Recipes()) }
