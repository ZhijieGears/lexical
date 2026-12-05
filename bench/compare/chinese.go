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

func sources(name string) string {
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
	return filepath.Join(dir, "data", name, "sources")
}

func packs(table string) map[string]*datapack.Pack {
	root, err := os.OpenRoot(sources(table))
	if err != nil {
		panic(err)
	}
	defer func() { _ = root.Close() }()
	r := data.Recipes()[table]
	builds := map[string]func(*os.Root, []datapack.Source) (datapack.Meta, []datapack.Row, error){"": r.Build}
	if r.Units != nil {
		builds = map[string]func(*os.Root, []datapack.Source) (datapack.Meta, []datapack.Row, error){}
		for _, u := range r.Units {
			builds[u] = r.Unit(u).Build
		}
	}
	out := map[string]*datapack.Pack{}
	for u, b := range builds {
		meta, rows, err := b(root, nil)
		if err != nil {
			panic(err)
		}
		meta.Name, meta.Snapshot = table+"-"+u, true
		b, err := datapack.Build(meta, rows)
		if err != nil {
			panic(err)
		}
		if out[u], err = datapack.Parse(b); err != nil {
			panic(err)
		}
	}
	return out
}

var OpenCC = sync.OnceValue(func() map[string]data.OpenCCConversion {
	cs, err := data.OpenCCConverters(packs("opencc")[datapack.LangUnit+"zh"])
	if err != nil {
		panic(err)
	}
	return cs
})

func conversion(c map[string]any) string { return param(c, "conversion", "") }

func ownChinese(c map[string]any, v string) string {
	conv := OpenCC()[conversion(c)]
	if param(c, "font_safe", false) {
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
