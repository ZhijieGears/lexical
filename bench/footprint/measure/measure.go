package measure

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	_ "github.com/ZhijieGears/lexical/gen"
)

func values() []string {
	files, _ := filepath.Glob(filepath.Join("..", "tests", "cases", "*.json"))
	var out []string
	for _, p := range files {
		b, err := os.ReadFile(p)
		if err != nil {
			panic(err)
		}
		var f struct {
			Cases []struct {
				Value string `json:"value"`
			} `json:"cases"`
		}
		if err := json.Unmarshal(b, &f); err != nil {
			panic(err)
		}
		for _, c := range f.Cases {
			out = append(out, c.Value)
		}
	}
	return out
}

func Run(f func(string)) {
	vs := values()
	for range 100 {
		for _, v := range vs {
			func() {
				defer func() { _ = recover() }()
				f(v)
			}()
		}
	}
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Printf("heap_bytes %d\n", m.HeapAlloc)
	runtime.KeepAlive(vs)
}
