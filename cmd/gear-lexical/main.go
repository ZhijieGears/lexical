package main

import (
	"os"

	gearkit "github.com/ZhijieGears/gearkit/go"

	"github.com/ZhijieGears/lexical"
)

var version = "dev"

func main() {
	os.Exit(gearkit.Main(gearkit.Gear{
		Name: "lexical", Version: version, Manifest: lexical.Manifest, Open: lexical.Open,
	}, os.Args[1:], os.Stdout, os.Stderr))
}
