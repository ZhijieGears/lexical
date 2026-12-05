package main

import (
	"time"

	"github.com/araddon/dateparse"

	"github.com/ZhijieGears/lexical/bench/footprint/measure"
)

func main() {
	measure.Run(func(v string) { _, _ = dateparse.ParseIn(v, time.UTC) }, nil)
}
