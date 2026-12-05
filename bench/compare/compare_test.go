package compare

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ZhijieGears/devkit/go/bench"
)

type caseFile struct {
	Cases []map[string]any `json:"cases"`
}

func load(tb testing.TB, p Part) []map[string]any {
	tb.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "tests", "cases", p.File))
	if err != nil {
		tb.Fatal(err)
	}
	var f caseFile
	if err := json.Unmarshal(b, &f); err != nil {
		tb.Fatal(err)
	}
	var out []map[string]any
	for _, c := range f.Cases {
		if p.Cases(c) {
			out = append(out, c)
		}
	}
	if len(out) == 0 {
		tb.Fatalf("%s: no cases", p.Name)
	}
	return out
}

func safe(f func(map[string]any, string) string, c map[string]any, v string) (out string) {
	defer func() {
		if recover() != nil {
			out = "\x00panic"
		}
	}()
	return f(c, v)
}

func want(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func TestCorrectness(t *testing.T) {
	for _, p := range Parts {
		cases := load(t, p)
		for _, c := range p.Candidates {
			var wrong []string
			for _, k := range cases {
				if safe(c.Run, k, str(k["value"])) != want(k[p.Want]) {
					wrong = append(wrong, str(k["value"]))
				}
			}
			t.Logf("CASES\t%s\t%s\t%d/%d\twrong %q", p.Name, c.Name, len(cases)-len(wrong), len(cases), wrong)
		}
	}
}

func BenchmarkText(b *testing.B) {
	var names []string
	for _, n := range strings.Split(os.Getenv("PARTS"), "\n") {
		if n != "" {
			names = append(names, n)
		}
	}
	parts, err := Find(names)
	if err != nil {
		b.Fatal(err)
	}
	for _, p := range parts {
		b.Run(BenchPart(p.Name), func(b *testing.B) { benchPart(b, p, load(b, p)) })
	}
}

func benchPart(b *testing.B, p Part, cases []map[string]any) {
	own := slices.IndexFunc(p.Candidates, func(c Candidate) bool { return c.Name == Own })
	cands := make([]bench.Candidate, len(p.Candidates))
	for i, c := range p.Candidates {
		for _, k := range cases {
			v := str(k["value"])
			cands[i].Calls = append(cands[i].Calls, func() { c.Run(k, v) })
			cands[i].Pass = append(cands[i].Pass, safe(c.Run, k, v) == want(k[p.Want]))
		}
	}
	bench.Part(b, own, cands)
}
