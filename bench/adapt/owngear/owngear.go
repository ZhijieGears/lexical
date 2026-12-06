package owngear

import (
	"os"
	"path/filepath"
	"sync"

	gearkit "github.com/ZhijieGears/gearkit/go"
	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/lexical"
)

var Gear = sync.OnceValue(func() *lexical.Gear {
	cache, err := os.UserCacheDir()
	if err != nil {
		panic(err)
	}
	dir := filepath.Join(cache, "gears", "load", "lexical")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		panic(err)
	}
	if err := datapack.Install(dir, lexical.Manifest); err != nil {
		panic(err)
	}
	g, _, err := lexical.New(dir, gearkit.LoadModes()["lazy"])
	if err != nil {
		panic(err)
	}
	return g
})
