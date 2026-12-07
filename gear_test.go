package lexical

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"maps"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	gearkit "github.com/ZhijieGears/gearkit/go"
	"github.com/ZhijieGears/gearkit/go/datapack"
	"go.yaml.in/yaml/v4"

	"github.com/ZhijieGears/lexical/internal/casejson"
)

var installed string

// The packages, about 270 MB, are installed once per manifest into the user cache, beside the cache gearkit's
// datapack.Fetch keeps (launchpad docs/platform/gears.md section 3.3): a test process, a mutant's included, reads them
// where they are and leaves nothing behind; a new manifest replaces the directory of the old one.
func TestMain(m *testing.M) {
	cache, err := os.UserCacheDir()
	if err != nil {
		panic(err)
	}
	sum := sha256.Sum256(Manifest)
	parent := filepath.Join(cache, "gears", "test", "lexical")
	installed = filepath.Join(parent, hex.EncodeToString(sum[:8]))
	old, _ := os.ReadDir(parent)
	for _, e := range old {
		if e.Name() != filepath.Base(installed) {
			_ = os.RemoveAll(filepath.Join(parent, e.Name()))
		}
	}
	if err := os.MkdirAll(installed, 0o750); err != nil {
		panic(err)
	}
	if err := datapack.Install(installed, Manifest); err != nil {
		panic(err)
	}
	os.Exit(m.Run())
}

func dataDir(t *testing.T) string {
	t.Helper()
	return installed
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

var batch = map[string]struct {
	field string
	item  []string
}{
	"normalizeText":  {"values", []string{"value"}},
	"decodeText":     {"values", []string{"value"}},
	"encodeText":     {"values", []string{"value"}},
	"mapPrivateUse":  {"values", []string{"value"}},
	"sortTexts":      {},
	"convertChinese": {"values", []string{"value"}},
	"toPinyin":       {"values", []string{"value"}},
	"romanize":       {"values", []string{"value"}},
	"convertKana":    {"values", []string{"value"}},
	"normalizeDate":  {"values", []string{"value"}},
	"segmentWords":   {"values", []string{"value"}},
	"detectLanguage": {"values", []string{"value"}},
}

func item(c map[string]any, keys []string) any {
	if len(keys) == 1 && !strings.Contains(keys[0], ":") {
		return c[keys[0]]
	}
	m := map[string]any{}
	for _, k := range keys {
		from, to, ok := strings.Cut(k, ":")
		if !ok {
			to = from
		}
		m[to] = c[from]
	}
	return m
}

func TestItemTakesTheBatchFields(t *testing.T) {
	c := map[string]any{"a": 1.0, "a_text": "x", "b": true, "params": map[string]any{}}
	for _, k := range []struct {
		keys []string
		want any
	}{
		{[]string{"a"}, 1.0},
		{[]string{"a_text:a"}, map[string]any{"a": "x"}},
		{[]string{"a_text:a", "b"}, map[string]any{"a": "x", "b": true}},
	} {
		if got := item(c, k.keys); !reflect.DeepEqual(got, k.want) {
			t.Errorf("item(%v) = %v, want %v", k.keys, got, k.want)
		}
	}
}

func TestCaseFilesKeepNumberText(t *testing.T) {
	path := filepath.Join(t.TempDir(), "op.json")
	if err := os.WriteFile(path, []byte(`{"operation": "op", "cases": [{"a": 1.10, "b": "1.10"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	f := readCases(t, path)
	if want := []map[string]any{{"a": json.Number("1.10"), "b": "1.10"}}; f.Operation != "op" || !reflect.DeepEqual(f.Cases, want) {
		t.Errorf("got %#v", f)
	}
}

type caseFile struct {
	Operation string           `json:"operation"`
	Echo      []string         `json:"echo"`
	Cases     []map[string]any `json:"cases"`
}

func readCases(t *testing.T, path string) caseFile {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var f caseFile
	if err := casejson.Decode(raw, &f); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	for i, c := range f.Cases {
		f.Cases[i] = casejson.ForBuild(c)
	}
	return f
}

func post(url string, body any) (int, string, []byte, error) {
	b, _ := json.Marshal(body)
	resp, err := http.Post(url, "application/json", bytes.NewReader(b))
	if err != nil {
		return 0, "", nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	out, err := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header.Get("Content-Type"), out, err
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

func TestServes(t *testing.T) {
	dir := dataDir(t)
	if len(paths(t)) == 0 {
		if _, err := Open(dir, gearkit.Config{}); err == nil {
			t.Fatal("the Gear starts without any operation in its contract")
		}
		return
	}
	s := serverWith(t, dir, gearkit.Config{})
	resp, err := http.Get(s.URL + "/manifest")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if b, _ := io.ReadAll(resp.Body); !bytes.Equal(b, Manifest) {
		t.Errorf("manifest: %s", b)
	}
	code, _, body, err := post(s.URL+"/nope", map[string]any{})
	if err != nil || code != http.StatusNotFound || !strings.Contains(string(body), gearkit.CodeNotFound) {
		t.Errorf("unknown path: %d %s %v", code, body, err)
	}
}

func caseFiles(t *testing.T) (map[string]string, []string) {
	t.Helper()
	paths := paths(t)
	files, _ := filepath.Glob(filepath.Join("tests", "cases", "*.json"))
	if len(files) != len(paths) {
		t.Fatalf("%d case files for %d operations", len(files), len(paths))
	}
	return paths, files
}

// Every case runs with every unit loaded at start-up, the default (launchpad docs/platform/performance.md section 2).
func TestCasesOverHTTP(t *testing.T) {
	paths, files := caseFiles(t)
	if len(files) == 0 {
		return
	}
	s := serverWith(t, dataDir(t), gearkit.Config{})
	for _, path := range files {
		for _, p := range caseProblems(s, paths, readCases(t, path), limits(t, paths)) {
			t.Error(p)
		}
	}
}

// unitCase names, for every load unit New registers, one case that uses it: the file in tests/cases and the case's
// note (launchpad docs/platform/performance.md section 2: one case per unit).
var unitCase = map[string]struct{ file, note string }{
	"normalize":          {"normalize-text.json", "full-width letters, digits and space (normalize)"},
	"charset-gb18030":    {"decode-text.json", "GB 18030 two-byte sequences (charset-gb18030)"},
	"charset-cjk":        {"decode-text.json", "Big5 (charset-cjk)"},
	"charset-singlebyte": {"decode-text.json", "a single-byte encoding (charset-singlebyte)"},
	"romanize":           {"romanize.json", "the Russian alphabet in ISO 9 (romanize)"},
	"langid":             {"detect-language.json", "a Latin-script sentence (lingua, langid)"},
	"lingua":             {"detect-language.json", "a Latin-script sentence (lingua, langid)"},
	"opencc":             {"convert-chinese.json", "s2t (opencc)"},
	"pinyin":             {"to-pinyin.json", "多音字 by their word (pinyin)"},
	"collation":          {"sort-texts.json", "Chinese by pinyin (collation)"},
	"dates":              {"normalize-date.json", "ISO 8601 in en-US (dates)"},
	"jieba-lang-zh":      {"segment-words.json", "Chinese (jieba-lang-zh)"},
	"ipadic-lang-ja":     {"segment-words.json", "Japanese (ipadic-lang-ja)"},
}

// caseUnit maps the lingua-lang-* packages to lingua, the unit that loads them together into one detector (load units:
// launchpad docs/platform/performance.md section 2).
func caseUnit(u string) string {
	if strings.HasPrefix(u, datapack.LangPackage("lingua", "")) {
		return "lingua"
	}
	return u
}

// In the lazy mode each unit loads on its first use, and several requests using it first at once are safe
// (launchpad docs/platform/performance.md section 2); gearcheck -race runs this under the race detector in CI.
func TestLazyUnitsLoadOnFirstUse(t *testing.T) {
	paths, _ := caseFiles(t)
	dir := dataDir(t)
	lazy := gearkit.LoadModes()["lazy"]
	_, units, err := New(dir, lazy)
	if len(paths) == 0 {
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range units.Names() {
		if _, ok := unitCase[caseUnit(u)]; !ok {
			t.Errorf("load unit %s has no case in unitCase", u)
		}
	}
	for u, c := range unitCase {
		if !slices.Contains(units.Names(), u) {
			t.Errorf("unitCase names %s, which is not a load unit", u)
			continue
		}
		f := readCases(t, filepath.Join("tests", "cases", c.file))
		f.Cases = slices.DeleteFunc(f.Cases, func(k map[string]any) bool { return k["note"] != c.note })
		if len(f.Cases) == 0 {
			t.Errorf("unit %s: no case noted %q in %s", u, c.note, c.file)
			continue
		}
		lim := limits(t, paths)
		t.Run(u, func(t *testing.T) {
			for _, p := range caseProblems(serverWith(t, dir, lazy), paths, f, lim) {
				t.Error(p)
			}
			s := serverWith(t, dir, lazy)
			var wg sync.WaitGroup
			problems := make([][]string, 8)
			for i := range problems {
				wg.Go(func() { problems[i] = caseProblems(s, paths, f, lim) })
			}
			wg.Wait()
			for _, p := range slices.Concat(problems...) {
				t.Error("concurrent first use: " + p)
			}
		})
	}
}

func limits(t *testing.T, paths map[string]string) map[string]int {
	t.Helper()
	out := map[string]int{}
	for op, path := range paths {
		if in := batch[op]; in.field != "" {
			out[op] = maxItems(t, path, in.field)
		}
	}
	return out
}

func caseProblems(s *httptest.Server, paths map[string]string, f caseFile, limits map[string]int) []string {
	in, ok := batch[f.Operation]
	if !ok {
		return []string{fmt.Sprintf("no batch field for %s", f.Operation)}
	}
	if in.field == "" {
		var out []string
		for _, c := range f.Cases {
			code, _, body, err := post(s.URL+paths[f.Operation], c["request"])
			var got map[string]any
			if err != nil || code != http.StatusOK || casejson.Decode(body, &got) != nil {
				out = append(out, fmt.Sprintf("%s: status %d %s %v", f.Operation, code, body, err))
				continue
			}
			if !casejson.Matches(got, c, nil, f.Echo) {
				out = append(out, fmt.Sprintf("%s %v:\n got  %v\n want %v", f.Operation, c["note"], got, casejson.Expected(c, nil, f.Echo)))
			}
		}
		return out
	}
	batches := map[string][]map[string]any{}
	var order []string
	for _, c := range f.Cases {
		key, _ := json.Marshal(c["params"])
		if _, ok := batches[string(key)]; !ok {
			order = append(order, string(key))
		}
		batches[string(key)] = append(batches[string(key)], c)
	}
	var out []string
	for _, key := range order {
		for cases := range slices.Chunk(batches[key], limits[f.Operation]) {
			out = append(out, batchProblems(s, paths[f.Operation], f, key, in.field, in.item, cases)...)
		}
	}
	return out
}

func batchProblems(s *httptest.Server, path string, f caseFile, key, field string, keys []string, cases []map[string]any) []string {
	req := map[string]any{}
	if p, ok := cases[0]["params"].(map[string]any); ok {
		maps.Copy(req, p)
	}
	items := []any{}
	for _, c := range cases {
		items = append(items, item(c, keys))
	}
	req[field] = items
	code, _, body, err := post(s.URL+path, req)
	if err != nil || code != http.StatusOK {
		return []string{fmt.Sprintf("%s: status %d %s %v", f.Operation, code, body, err)}
	}
	var got struct{ Results []map[string]any }
	if err := casejson.Decode(body, &got); err != nil {
		return []string{fmt.Sprintf("%s: %v", f.Operation, err)}
	}
	if len(got.Results) != len(cases) {
		return []string{fmt.Sprintf("%s %s: %d results for %d cases", f.Operation, key, len(got.Results), len(cases))}
	}
	var out []string
	for i, c := range cases {
		if !casejson.Matches(got.Results[i], c, keys, f.Echo) {
			out = append(out, fmt.Sprintf("%s %v %v %v:\n got  %v\n want %v", f.Operation, c["note"], item(c, keys), c["params"], got.Results[i], casejson.Expected(c, keys, f.Echo)))
		}
	}
	return out
}

// Each case says where its expected values come from (launchpad docs/platform/gears.md section 2.4): source is an
// https URL of the outside source, or reference when the reference implementation in tests/make or the vectors
// in tests/sources gave them. Fields the implementation echoes are listed in the file's echo and not compared.
func TestCaseSources(t *testing.T) {
	_, files := caseFiles(t)
	_, errMake := os.Stat(filepath.Join("tests", "make"))
	_, errSources := os.Stat(filepath.Join("tests", "sources"))
	for _, path := range files {
		f := readCases(t, path)
		for i, c := range f.Cases {
			switch src, _ := c["source"].(string); {
			case strings.HasPrefix(src, "https://"):
			case src == "reference" && (errMake == nil || errSources == nil):
			case src == "reference":
				t.Errorf("%s case %d (%v): source reference, but there is no tests/make or tests/sources", path, i, c["note"])
			default:
				t.Errorf("%s case %d (%v): source %q is neither an https URL nor reference", path, i, c["note"], c["source"])
			}
		}
	}
}

// A generator in tests/make writes the case files it makes into the directory it is given, under the names they
// have in tests/; they must equal the committed ones. It never calls the implementation under test (launchpad
// docs/platform/gears.md section 2.4), which would write the implementation's output back as expected values.
func TestGeneratedCasesAreCurrent(t *testing.T) {
	if _, err := os.Stat(filepath.Join("tests", "make")); os.IsNotExist(err) {
		return
	}
	deps, err := exec.Command("go", "list", "-deps", "-test=false", "./tests/make").Output()
	if err != nil {
		t.Fatalf("go list ./tests/make: %v", err)
	}
	const module = "github.com/ZhijieGears/lexical"
	for _, d := range strings.Fields(string(deps)) {
		if d == module || (strings.HasPrefix(d, module+"/") && !strings.HasPrefix(d, module+"/tests/make") && d != module+"/internal/casejson") {
			t.Errorf("tests/make imports %s: generators do not call the implementation under test", d)
		}
	}
	out := t.TempDir()
	if b, err := exec.Command("go", "run", "./tests/make", out).CombinedOutput(); err != nil {
		t.Fatalf("go run ./tests/make: %v\n%s", err, b)
	}
	made := 0
	err = filepath.WalkDir(out, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(out, path)
		made++
		want, err := os.ReadFile(filepath.Join("tests", rel))
		got, _ := os.ReadFile(path)
		if err != nil || !bytes.Equal(got, want) {
			t.Errorf("tests/%s differs from what tests/make writes (%v): run go run ./tests/make tests and commit", rel, err)
		}
		return nil
	})
	if err != nil || made == 0 {
		t.Errorf("tests/make wrote no files: %v", err)
	}
}

func maxItems(t *testing.T, path, field string) int {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("contract", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := yaml.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	at := func(v any, keys ...string) any {
		for _, k := range keys {
			m, _ := v.(map[string]any)
			v = m[k]
			if r, _ := v.(map[string]any); r != nil {
				if ref, ok := r["$ref"].(string); ok {
					v = doc
					for _, part := range strings.Split(strings.TrimPrefix(ref, "#/"), "/") {
						m, _ := v.(map[string]any)
						v = m[part]
					}
				}
			}
		}
		return v
	}
	n, ok := at(doc, "paths", path, "post", "requestBody", "content", "application/json", "schema", "properties", field, "maxItems").(int)
	if !ok {
		return math.MaxInt
	}
	return n
}

var rejected = []struct {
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

func TestRejectedRequests(t *testing.T) {
	server := sync.OnceValue(func() *httptest.Server { return serverWith(t, dataDir(t), gearkit.Config{}) })
	for _, c := range rejected {
		code, ct, body, err := post(server().URL+c.path, c.body)
		var p map[string]any
		_ = json.Unmarshal(body, &p)
		if err != nil || code != http.StatusBadRequest || ct != "application/problem+json" || p["code"] != gearkit.CodeInvalidRequest || p["retryable"] != false {
			t.Errorf("%s: %d %s %s", c.name, code, ct, body)
		}
	}
}

// An operation whose data package is not installed answers gear.data_missing; the others work (launchpad
// docs/platform/gears.md section 3.3).
func TestOperationsWithoutTheirDataPackage(t *testing.T) {
	for mode, c := range gearkit.LoadModes() {
		t.Run(mode, func(t *testing.T) {
			s := serverWith(t, t.TempDir(), c)
			for path, req := range map[string]any{
				"/text/convert-chinese": map[string]any{"conversion": "s2t", "values": []string{"汉"}},
				"/text/pinyin":          map[string]any{"values": []string{"汉"}},
				"/text/sort":            map[string]any{"language": "en", "values": []string{"a"}},
				"/text/normalize-date":  map[string]any{"language": "en", "values": []string{"2026-12-04"}},
				"/text/segment-words":   map[string]any{"language": "zh", "values": []string{"我"}},
				"/text/detect-language": map[string]any{"values": []string{"hello"}},
			} {
				code, _, body, err := post(s.URL+path, req)
				var p map[string]any
				_ = json.Unmarshal(body, &p)
				if err != nil || code != http.StatusServiceUnavailable || p["code"] != gearkit.CodeDataMissing {
					t.Errorf("%s without its data package: %d %s %v", path, code, body, err)
				}
			}
			code, _, body, err := post(s.URL+"/text/normalize", map[string]any{"values": []string{"Ａ"}})
			if err != nil || code != http.StatusOK {
				t.Errorf("normalize without data packages: %d %s %v", code, body, err)
			}
			code, _, body, err = post(s.URL+"/text/segment-words", map[string]any{"language": "en", "values": []string{"a"}})
			if err != nil || code != http.StatusOK || !strings.Contains(string(body), "unsupported-language") {
				t.Errorf("segmenting a language without a data package: %d %s %v", code, body, err)
			}
		})
	}
}

// With only some lingua-lang-* packages installed, a text is told apart among those languages, and a request naming a
// language not installed answers gear.data_missing (launchpad docs/platform/gears.md section 3.3).
func TestDetectAmongInstalledLanguages(t *testing.T) {
	dir := t.TempDir()
	for _, l := range []string{"en", "de"} {
		name := datapack.LangPackage("lingua", l) + ".gpk"
		b, err := os.ReadFile(filepath.Join(dataDir(t), name))
		if err == nil {
			err = os.WriteFile(filepath.Join(dir, name), b, 0o600)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	s := serverWith(t, dir, gearkit.Config{})
	// "Bonjour tout le monde" is French; among English and German the lingua-go v1.4.0 n-gram models give German.
	code, _, body, err := post(s.URL+"/text/detect-language", map[string]any{"values": []string{"Bonjour tout le monde, comment allez-vous ?", "The weather is nice today."}})
	var got struct{ Results []map[string]any }
	if err == nil {
		err = json.Unmarshal(body, &got)
	}
	if err != nil || code != http.StatusOK || len(got.Results) != 2 || got.Results[1]["language"] != "en" || got.Results[0]["language"] == "fr" {
		t.Errorf("among en and de: %d %s %v", code, body, err)
	}
	code, _, body, err = post(s.URL+"/text/detect-language", map[string]any{"languages": []string{"en", "fr"}, "values": []string{"hello"}})
	var p map[string]any
	_ = json.Unmarshal(body, &p)
	if err != nil || code != http.StatusServiceUnavailable || p["code"] != gearkit.CodeDataMissing {
		t.Errorf("naming fr, not installed: %d %s %v", code, body, err)
	}
}
