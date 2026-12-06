package cases

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"github.com/ZhijieGears/lexical/internal/casejson"
	"github.com/ZhijieGears/lexical/ops"
)

type Source struct {
	File     string
	Select   func(c map[string]any) bool
	Generate func() []map[string]any
}

var Sources = map[string]Source{
	"全角与半角":                {File: "normalize-text.json", Select: hasWidthForm},
	"数字与空白":                {File: "normalize-text.json", Select: func(c map[string]any) bool { return !hasWidthForm(c) && !changesForm(c) }},
	"Unicode 规范形式":         {File: "normalize-text.json", Select: func(c map[string]any) bool { return !hasWidthForm(c) && changesForm(c) }},
	"GB 18030 与 GBK 的解码":   {File: "decode-text.json", Select: encodings(gb...)},
	"GB 18030 与 GBK 的编码":   {File: "encode-text.json", Select: encodings(gb...)},
	"Big5、EUC-KR 与日文编码的解码": {File: "decode-text.json", Select: encodings(cjk...)},
	"Big5、EUC-KR 与日文编码的编码": {File: "encode-text.json", Select: encodings(cjk...)},
	"单字节编码、UTF-8 与 UTF-16": {File: "decode-text.json", Select: func(c map[string]any) bool { return !encodings(append(cjk, gb...)...)(c) }},
	"私用区码位映射":              {File: "map-private-use.json"},
	"Unicode 排序与各语言的规则":    {File: "sort-texts.json", Select: func(c map[string]any) bool { return len(SortValues(c)) != 1000 }},
	"排序 1000 个值":           {File: "sort-texts.json", Select: func(c map[string]any) bool { return len(SortValues(c)) == 1000 }},
	"繁简转换":                 {File: "convert-chinese.json"},
	"汉字转拼音":                {File: "to-pinyin.json"},
	"平假名与片假名、假名转罗马字":       {File: "romanize.json", Select: func(c map[string]any) bool { return has(c, unicode.Hiragana) || has(c, unicode.Katakana) }},
	"谚文转罗马字":               {File: "romanize.json", Select: func(c map[string]any) bool { return has(c, unicode.Hangul) }},
	"西里尔字母的拉丁转写":           {File: "romanize.json", Select: func(c map[string]any) bool { return has(c, unicode.Cyrillic) }},
	"日期的写法":                {File: "normalize-date.json"},
	"中文分词":                 {File: "segment-words.json", Select: segment("zh", false)},
	"中文词性":                 {File: "segment-words.json", Select: segment("zh", true)},
	"日文分词":                 {File: "segment-words.json", Select: segment("ja", false)},
	"日文词性":                 {File: "segment-words.json", Select: segment("ja", true)},
	"语言识别":                 {File: "detect-language.json", Select: func(c map[string]any) bool { return c["params"] == nil }},
}

var (
	gb  = []string{"gb18030", "gbk"}
	cjk = []string{"big5", "euc-kr", "shift_jis", "euc-jp", "iso-2022-jp"}
)

// Param gives a batch parameter of a case, or its default.
func Param[T any](c map[string]any, k string, def T) T {
	p, _ := c["params"].(map[string]any)
	if v, ok := p[k].(T); ok {
		return v
	}
	return def
}

func Value(c map[string]any) string {
	s, _ := c["value"].(string)
	return s
}

// SortValues are the texts of a sortTexts case, whose case is the whole request.
func SortValues(c map[string]any) []string {
	r, _ := c["request"].(map[string]any)
	list, _ := r["values"].([]any)
	out := make([]string, len(list))
	for i, v := range list {
		out[i], _ = v.(string)
	}
	return out
}

func has(c map[string]any, t *unicode.RangeTable) bool {
	return strings.ContainsFunc(Value(c), func(r rune) bool { return unicode.Is(t, r) })
}

func hasWidthForm(c map[string]any) bool {
	return strings.ContainsFunc(Value(c), func(r rune) bool { return r == 0x3000 || r >= 0xFF01 && r <= 0xFFEE })
}

func changesForm(c map[string]any) bool {
	switch Param(c, "form", "NFC") {
	case "NFC":
		return !norm.NFC.IsNormalString(Value(c))
	case "NFKC":
		return !norm.NFKC.IsNormalString(Value(c))
	}
	return false
}

func encodings(names ...string) func(map[string]any) bool {
	return func(c map[string]any) bool { return slices.Contains(names, Param(c, "encoding", "")) }
}

func segment(lang string, tagged bool) func(map[string]any) bool {
	return func(c map[string]any) bool {
		return ops.SegmentLanguage(Param(c, "language", "")) == lang && Param(c, "part_of_speech", false) == tagged
	}
}

func Of(part string) (Source, error) {
	s, ok := Sources[part]
	if !ok {
		return Source{}, fmt.Errorf("no case source for part %q in bench/cases", part)
	}
	return s, nil
}

func (s Source) Read(part, root string) ([]map[string]any, []string, error) {
	var out []map[string]any
	var echo []string
	if s.File != "" {
		b, err := os.ReadFile(filepath.Join(root, "tests", "cases", s.File))
		if err != nil {
			return nil, nil, err
		}
		var f struct {
			Echo  []string         `json:"echo"`
			Cases []map[string]any `json:"cases"`
		}
		if err := casejson.Decode(b, &f); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", s.File, err)
		}
		echo = f.Echo
		for _, c := range f.Cases {
			if s.Select == nil || s.Select(c) {
				out = append(out, c)
			}
		}
	}
	if s.Generate != nil {
		out = append(out, s.Generate()...)
	}
	if len(out) == 0 {
		return nil, nil, fmt.Errorf("%s: no cases selected from the file %q and none generated", part, s.File)
	}
	return out, echo, nil
}

// Root is the Gear's repository: the nearest directory up from the working directory that holds gear.yaml, so that
// an adapter reads the Gear's files from the compare tests and the footprint programs alike.
func Root() string {
	dir, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "gear.yaml")); err == nil {
			return dir
		}
		up := filepath.Dir(dir)
		if up == dir {
			panic("no gear.yaml above the working directory")
		}
		dir = up
	}
}
