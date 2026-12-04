package compare

import (
	"errors"
	"os"
	"path/filepath"
	"sync"

	"github.com/ZhijieGears/gearkit/go/datapack"
	liuzl "github.com/liuzl/gocc"
	longbridge "github.com/longbridgeapp/opencc"

	"github.com/ZhijieGears/lexical/data"
)

var OpenCC = sync.OnceValue(func() map[string]data.OpenCCConversion {
	dir, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "gear.yaml")); err == nil {
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			panic(errors.New("no gear.yaml above the working directory"))
		}
		dir = parent
	}
	root, err := os.OpenRoot(filepath.Join(dir, "data", "opencc", "sources"))
	if err != nil {
		panic(err)
	}
	defer func() { _ = root.Close() }()
	meta, rows, err := data.Recipes["opencc"].Build(root, nil)
	if err != nil {
		panic(err)
	}
	meta.Name, meta.Snapshot = "opencc", true
	b, err := datapack.Build(meta, rows)
	if err != nil {
		panic(err)
	}
	p, err := datapack.Parse(b)
	if err != nil {
		panic(err)
	}
	cs, err := data.OpenCCConverters(p)
	if err != nil {
		panic(err)
	}
	return cs
})

func conversion(c map[string]any) string { return param(c, "conversion", "") }

func ownChinese(c map[string]any, v string) string {
	conv := OpenCC()[conversion(c)]
	if param(c, "fontSafe", false) {
		return conv.FontSafe.Convert(v)
	}
	return conv.Full.Convert(v)
}

type converter interface{ Convert(string) (string, error) }

func cached[C converter](open func(string) (C, error)) func(c map[string]any, v string) string {
	var mu sync.Mutex
	made := map[string]converter{}
	return func(c map[string]any, v string) string {
		mu.Lock()
		cc, ok := made[conversion(c)]
		if !ok {
			n, err := open(conversion(c))
			if err == nil {
				cc = n
			}
			made[conversion(c)] = cc
		}
		mu.Unlock()
		if cc == nil {
			return "conversion not supported"
		}
		out, err := cc.Convert(v)
		if err != nil {
			return err.Error()
		}
		return out
	}
}

var (
	longbridgeChinese = cached(longbridge.New)
	liuzlChinese      = cached(liuzl.New)
)
