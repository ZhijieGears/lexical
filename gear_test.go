package lexical

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	gearkit "github.com/ZhijieGears/gearkit/go"
	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/lexical/data"
)

var dataDir string

var packages = []string{"collation", "dates", "ipadic", "jieba", "lingua", "opencc", "pinyin"}

func TestMain(m *testing.M) {
	os.Exit(func() int {
		cache, err := os.MkdirTemp("", "lexical-cache")
		if err != nil {
			panic(err)
		}
		defer func() { _ = os.RemoveAll(cache) }()
		if err := os.Setenv("XDG_CACHE_HOME", cache); err != nil {
			panic(err)
		}
		if dataDir, err = os.MkdirTemp("", "lexical-data"); err != nil {
			panic(err)
		}
		defer func() { _ = os.RemoveAll(dataDir) }()
		for _, name := range packages {
			args := []string{"build", name, filepath.Join("data", name, "sources"), dataDir}
			if err := build.Run(Manifest, data.Recipes(), args, io.Discard); err != nil {
				panic(err)
			}
		}
		return m.Run()
	}())
}

func testServer(t *testing.T) *httptest.Server {
	t.Helper()
	return serverWith(t, dataDir, gearkit.Config{})
}

func serverWith(t *testing.T, dir string, c gearkit.Config) *httptest.Server {
	t.Helper()
	h, err := Open(dir, c)
	if err != nil {
		t.Fatal(err)
	}
	s := httptest.NewServer(gearkit.Mux(gearkit.Gear{Name: "lexical", Version: "test", Manifest: Manifest, Handler: h},
		false, slog.New(slog.NewJSONHandler(io.Discard, nil))))
	t.Cleanup(s.Close)
	return s
}

func paths(t *testing.T) map[string]string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("contract", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	path := ""
	for _, line := range strings.Split(string(b), "\n") {
		if strings.HasPrefix(line, "  /") && strings.HasSuffix(line, ":") {
			path = strings.TrimSuffix(strings.TrimSpace(line), ":")
		} else if id, ok := strings.CutPrefix(strings.TrimSpace(line), "operationId: "); ok {
			out[id] = path
		}
	}
	return out
}

func params(c map[string]any) map[string]any {
	p := map[string]any{}
	if m, ok := c["params"].(map[string]any); ok {
		for k, v := range m {
			p[k] = v
		}
	}
	return p
}

func results(c map[string]any) map[string]any {
	r := map[string]any{}
	for k, v := range c {
		if k != "params" && k != "value" {
			r[k] = v
		}
	}
	return r
}

func post(t *testing.T, url string, body any) (int, string, []byte) {
	t.Helper()
	b, _ := json.Marshal(body)
	resp, err := http.Post(url, "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	out, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header.Get("Content-Type"), out
}

func TestManifestListsEveryOperation(t *testing.T) {
	if !strings.Contains(string(Manifest), "name: lexical\n") {
		t.Fatalf("manifest: %s", Manifest)
	}
	for op := range paths(t) {
		if !strings.Contains(string(Manifest), "  "+op+":") {
			t.Errorf("gear.yaml does not list %s", op)
		}
	}
}

func TestCasesOverHTTP(t *testing.T) {
	for mode, c := range gearkit.LoadModes() {
		t.Run(mode, func(t *testing.T) { casesOverHTTP(t, serverWith(t, dataDir, c)) })
	}
}

func casesOverHTTP(t *testing.T, s *httptest.Server) {
	paths := paths(t)
	files, _ := filepath.Glob(filepath.Join("tests", "cases", "*.json"))
	if len(files) != len(paths) {
		t.Fatalf("%d case files for %d operations", len(files), len(paths))
	}
	for _, path := range files {
		raw, _ := os.ReadFile(path)
		var f struct {
			Operation string           `json:"operation"`
			Cases     []map[string]any `json:"cases"`
		}
		if err := json.Unmarshal(raw, &f); err != nil {
			t.Fatal(err)
		}
		batches := map[string][]map[string]any{}
		var order []string
		for _, c := range f.Cases {
			if list, ok := c["value"].([]any); ok {
				req := params(c)
				req["values"] = list
				code, _, body := post(t, s.URL+paths[f.Operation], req)
				var got map[string]any
				if err := json.Unmarshal(body, &got); code != 200 || err != nil {
					t.Fatalf("%s: status %d %s", f.Operation, code, body)
				}
				if want := results(c); !reflect.DeepEqual(got, want) {
					t.Errorf("%s %v:\n got  %v\n want %v", f.Operation, list, got, want)
				}
				continue
			}
			key, _ := json.Marshal(params(c))
			if _, ok := batches[string(key)]; !ok {
				order = append(order, string(key))
			}
			batches[string(key)] = append(batches[string(key)], c)
		}
		for _, key := range order {
			cases := batches[key]
			req := params(cases[0])
			values := []any{}
			for _, c := range cases {
				values = append(values, c["value"])
			}
			req["values"] = values
			code, _, body := post(t, s.URL+paths[f.Operation], req)
			if code != 200 {
				t.Fatalf("%s: status %d %s", f.Operation, code, body)
			}
			var got struct{ Results []map[string]any }
			if err := json.Unmarshal(body, &got); err != nil {
				t.Fatal(err)
			}
			for i, c := range cases {
				if want := results(c); !reflect.DeepEqual(got.Results[i], want) {
					t.Errorf("%s %q:\n got  %v\n want %v", f.Operation, c["value"], got.Results[i], want)
				}
			}
		}
	}
}

func TestRejectedRequests(t *testing.T) {
	s := testServer(t)
	cases := []struct {
		name, path string
		body       any
	}{
		{"no values", "/text/normalize", map[string]any{}},
		{"empty batch", "/text/normalize", map[string]any{"values": []string{}}},
		{"too many", "/text/normalize", map[string]any{"values": make([]string, 1001)}},
		{"too long", "/text/normalize", map[string]any{"values": []string{strings.Repeat("a", 65537)}}},
		{"unknown width", "/text/normalize", map[string]any{"values": []string{"a"}, "width": "half"}},
		{"unknown form", "/text/normalize", map[string]any{"values": []string{"a"}, "form": "NFD"}},
		{"not json", "/text/normalize", "{"},
		{"unknown encoding", "/charset/decode", map[string]any{"encoding": "utf-7", "values": []string{"QQ=="}}},
		{"not base64", "/charset/decode", map[string]any{"encoding": "gb18030", "values": []string{"%%%"}}},
		{"no encoding", "/charset/encode", map[string]any{"values": []string{"a"}}},
		{"unknown strength", "/text/sort", map[string]any{"language": "en", "values": []string{"a"}, "strength": "quaternary"}},
		{"no language", "/text/sort", map[string]any{"values": []string{"a"}}},
		{"unknown mapping", "/charset/map-private-use", map[string]any{"mapping": "big5", "values": []string{"a"}}},
		{"unknown conversion", "/text/convert-chinese", map[string]any{"conversion": "s2x", "values": []string{"a"}}},
		{"no conversion", "/text/convert-chinese", map[string]any{"values": []string{"a"}}},
		{"unknown pinyin style", "/text/pinyin", map[string]any{"style": "zhuyin", "values": []string{"a"}}},
		{"long separator", "/text/pinyin", map[string]any{"separator": "123456789", "values": []string{"a"}}},
		{"unknown japanese system", "/text/romanize", map[string]any{"japanese": "wapuro", "values": []string{"a"}}},
		{"unknown cyrillic system", "/text/romanize", map[string]any{"cyrillic": "gost", "values": []string{"a"}}},
		{"no date language", "/text/normalize-date", map[string]any{"values": []string{"2026-12-04"}}},
		{"bad reference", "/text/normalize-date", map[string]any{"language": "en", "reference": "4/12/2026", "values": []string{"a"}}},
		{"no segment language", "/text/segment-words", map[string]any{"values": []string{"我"}}},
		{"segment value too long", "/text/segment-words", map[string]any{"language": "zh", "values": []string{strings.Repeat("我", 4097)}}},
		{"undetectable language", "/text/detect-language", map[string]any{"languages": []string{"en", "yue"}, "values": []string{"a"}}},
		{"one language to detect", "/text/detect-language", map[string]any{"languages": []string{"en"}, "values": []string{"a"}}},
		{"detect value too long", "/text/detect-language", map[string]any{"values": []string{strings.Repeat("a", 4097)}}},
		{"no kana target", "/text/convert-kana", map[string]any{"values": []string{"a"}}},
	}
	for _, c := range cases {
		code, ct, body := post(t, s.URL+c.path, c.body)
		var p map[string]any
		_ = json.Unmarshal(body, &p)
		if code != 400 || ct != "application/problem+json" || p["code"] != gearkit.CodeInvalidRequest || p["retryable"] != false {
			t.Errorf("%s: %d %s %s", c.name, code, ct, body)
		}
	}
	code, _, body := post(t, s.URL+"/nope", map[string]any{"values": []string{"x"}})
	if code != 404 || !strings.Contains(string(body), gearkit.CodeNotFound) {
		t.Errorf("unknown path: %d %s", code, body)
	}
}

func TestOperationsWithoutTheirDataPackage(t *testing.T) {
	for mode, c := range gearkit.LoadModes() {
		t.Run(mode, func(t *testing.T) { operationsWithoutTheirDataPackage(t, serverWith(t, t.TempDir(), c)) })
	}
}

func operationsWithoutTheirDataPackage(t *testing.T, s *httptest.Server) {
	for path, req := range map[string]any{
		"/text/convert-chinese": map[string]any{"conversion": "s2t", "values": []string{"汉"}},
		"/text/pinyin":          map[string]any{"values": []string{"汉"}},
		"/text/sort":            map[string]any{"language": "en", "values": []string{"a"}},
		"/text/normalize-date":  map[string]any{"language": "en", "values": []string{"2026-12-04"}},
		"/text/segment-words":   map[string]any{"language": "zh", "values": []string{"我"}},
		"/text/detect-language": map[string]any{"values": []string{"hello"}},
	} {
		code, _, body := post(t, s.URL+path, req)
		var p map[string]any
		_ = json.Unmarshal(body, &p)
		if code != http.StatusServiceUnavailable || p["code"] != gearkit.CodeDataMissing {
			t.Errorf("%s without its data package: %d %s", path, code, body)
		}
	}
	code, _, body := post(t, s.URL+"/text/normalize", map[string]any{"values": []string{"Ａ"}})
	if code != http.StatusOK {
		t.Errorf("normalize without data packages: %d %s", code, body)
	}
	code, _, body = post(t, s.URL+"/text/segment-words", map[string]any{"language": "en", "values": []string{"a"}})
	if code != http.StatusOK || !strings.Contains(string(body), "unsupported-language") {
		t.Errorf("segmenting a language without a data package: %d %s", code, body)
	}
}

// Built from the recorded sources, every package of every table is the one gear.yaml lists (gearkit v0.4.2 build
// release).
func TestPackagesAreTheReleasedOnes(t *testing.T) {
	for _, name := range packages {
		if err := build.Run(Manifest, data.Recipes(), []string{"release", name, dataDir}, io.Discard); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// Installed alone, the common package of a table split by language serves the languages CLDR has no data for (root)
// and leaves the others data_missing instead of answering them from root (launchpad docs/platform/gears.md
// section 3.3).
func TestLanguageNotInstalled(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"collation-common.gpk", "dates-common.gpk"} {
		b, err := os.ReadFile(filepath.Join(dataDir, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for mode, c := range gearkit.LoadModes() {
		t.Run(mode, func(t *testing.T) {
			s := serverWith(t, dir, c)
			for _, tag := range []string{"xx", "und", "en"} {
				want := http.StatusOK
				if tag == "en" {
					want = http.StatusServiceUnavailable
				}
				for path, req := range map[string]any{
					"/text/sort":           map[string]any{"language": tag, "values": []string{"b", "a"}},
					"/text/normalize-date": map[string]any{"language": tag, "values": []string{"2026-12-05"}},
				} {
					if code, _, body := post(t, s.URL+path, req); code != want {
						t.Errorf("%s %s: %d %s, want %d", path, tag, code, body, want)
					}
				}
			}
		})
	}
}
