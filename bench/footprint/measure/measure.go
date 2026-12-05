package measure

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/ZhijieGears/devkit/go/bench"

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

type testCase struct {
	value string
	list  []string
}

func Run(each func(string), list func([]string)) {
	bench.Footprint(func() []testCase {
		vs, ls := cases(filepath.Join("..", "tests", "cases"))
		out := make([]testCase, 0, len(vs)+len(ls))
		for _, v := range vs {
			out = append(out, testCase{value: v})
		}
		for _, l := range ls {
			out = append(out, testCase{list: l})
		}
		return out
	}, func(c testCase) {
		switch {
		case c.list != nil && list != nil:
			list(c.list)
		case c.list == nil && each != nil:
			each(c.value)
		}
	})
}
