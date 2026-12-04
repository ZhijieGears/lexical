package measure

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	_ "github.com/ZhijieGears/lexical/gen"
)

func cases(dir string) (values []string, lists [][]string) {
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		panic(err)
	}
	for _, p := range files {
		b, err := os.ReadFile(p)
		if err != nil {
			panic(err)
		}
		var f struct {
			Cases []struct {
				Value json.RawMessage `json:"value"`
			} `json:"cases"`
		}
		if err := json.Unmarshal(b, &f); err != nil {
			panic(fmt.Errorf("%s: %w", p, err))
		}
		for _, c := range f.Cases {
			var v string
			if json.Unmarshal(c.Value, &v) == nil {
				values = append(values, v)
				continue
			}
			var l []string
			if err := json.Unmarshal(c.Value, &l); err != nil {
				panic(fmt.Errorf("%s: value %s is neither a text nor a list of texts", p, c.Value))
			}
			lists = append(lists, l)
		}
	}
	return values, lists
}

func Run(each func(string), list func([]string)) {
	vs, ls := cases(filepath.Join("..", "tests", "cases"))
	for range 100 {
		for _, v := range vs {
			if each != nil {
				func() {
					defer func() { _ = recover() }()
					each(v)
				}()
			}
		}
		for _, l := range ls {
			if list != nil {
				func() {
					defer func() { _ = recover() }()
					list(l)
				}()
			}
		}
	}
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Printf("heap_bytes %d\n", m.HeapAlloc)
	runtime.KeepAlive(vs)
	runtime.KeepAlive(ls)
	runtime.KeepAlive(each)
	runtime.KeepAlive(list)
}
