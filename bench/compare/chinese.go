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

func pack(name string) *datapack.Pack {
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
	root, err := os.OpenRoot(filepath.Join(dir, "data", name, "sources"))
	if err != nil {
		panic(err)
	}
	defer func() { _ = root.Close() }()
	meta, rows, err := data.Recipes[name].Build(root, nil)
	if err != nil {
		panic(err)
	}
	meta.Name, meta.Snapshot = name, true
	b, err := datapack.Build(meta, rows)
	if err != nil {
		panic(err)
	}
	p, err := datapack.Parse(b)
	if err != nil {
		panic(err)
	}
	return p
}

var OpenCC = sync.OnceValue(func() map[string]data.OpenCCConversion {
	cs, err := data.OpenCCConverters(pack("opencc"))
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
