package ops

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/ZhijieGears/lexical/gen"
)

type caseFile struct {
	Operation string           `json:"operation"`
	Cases     []map[string]any `json:"cases"`
}

func loadCases(t testing.TB, name string) caseFile {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "tests", "cases", name))
	if err != nil {
		t.Fatal(err)
	}
	var f caseFile
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	return f
}

func param[T any](c map[string]any, k string, def T) T {
	p, _ := c["params"].(map[string]any)
	if v, ok := p[k].(T); ok {
		return v
	}
	return def
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

type marshaler interface{ MarshalJSON() ([]byte, error) }

var run = map[string]func(c map[string]any) marshaler{
	"decode-text.json": func(c map[string]any) marshaler {
		b, err := base64.StdEncoding.DecodeString(str(c["value"]))
		if err != nil {
			panic(err)
		}
		r := Decode(gen.Encoding(param(c, "encoding", "")), b)
		return &r
	},
	"encode-text.json": func(c map[string]any) marshaler {
		r := Encode(gen.Encoding(param(c, "encoding", "")), str(c["value"]))
		return &r
	},
	"map-private-use.json": func(c map[string]any) marshaler {
		r := MapPrivateUse(gen.PrivateUseRequestMapping(param(c, "mapping", "")), str(c["value"]))
		return &r
	},
	"normalize-text.json": func(c map[string]any) marshaler {
		r := Normalize(NormalizeOptions{
			Width:      gen.NormalizeRequestWidth(param(c, "width", "standard")),
			Digits:     param(c, "digits", true),
			Whitespace: param(c, "whitespace", true),
			Form:       gen.NormalizeRequestForm(param(c, "form", "NFC")),
		}, str(c["value"]))
		return &r
	},
	"romanize.json": func(c map[string]any) marshaler {
		r := Romanize(RomanizeOptions{
			Japanese: gen.RomanizeRequestJapanese(param(c, "japanese", "hepburn")),
			Korean:   gen.RomanizeRequestKorean(param(c, "korean", "revised")),
			Cyrillic: gen.RomanizeRequestCyrillic(param(c, "cyrillic", "iso9")),
		}, str(c["value"]))
		return &r
	},
	"convert-kana.json": func(c map[string]any) marshaler {
		r := ConvertKana(gen.ConvertKanaRequestTo(param(c, "to", "")), str(c["value"]))
		return &r
	},
}

var withData = map[string]bool{"normalize-date.json": true, "segment-words.json": true, "detect-language.json": true, "convert-chinese.json": true, "to-pinyin.json": true, "sort-texts.json": true}

func TestCases(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join("..", "tests", "cases", "*.json"))
	for _, path := range files {
		name := filepath.Base(path)
		check, ok := run[name]
		if withData[name] {
			continue
		}
		if !ok {
			t.Errorf("%s: no check runs these cases", name)
			continue
		}
		for _, c := range loadCases(t, name).Cases {
			want := map[string]any{}
			for k, v := range c {
				if k != "params" && k != "value" {
					want[k] = v
				}
			}
			b, err := check(c).MarshalJSON()
			if err != nil {
				t.Fatal(err)
			}
			var got map[string]any
			if err := json.Unmarshal(b, &got); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("%s %q %v:\n got  %q\n want %q", name, c["value"], c["params"], got, want)
			}
		}
	}
}
