package main

import (
	"fmt"
	"os"

	gearkit "github.com/ZhijieGears/gearkit/go"

	"github.com/ZhijieGears/lexical"
)

var version = "dev"

func main() {
	h, err := lexical.Handler(lexical.New())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(gearkit.Main(gearkit.Gear{
		Name: "lexical", Version: version, Manifest: lexical.Manifest, Handler: h,
	}, os.Args[1:], os.Stdout, os.Stderr))
}
