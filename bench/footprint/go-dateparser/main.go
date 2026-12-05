package main

import (
	dps "github.com/markusmobius/go-dateparser"

	"github.com/ZhijieGears/lexical/bench/footprint/measure"
)

func main() {
	cfg := &dps.Configuration{Languages: []string{"en"}}
	measure.Run(func(v string) { _, _ = dps.Parse(cfg, v) }, nil)
}
