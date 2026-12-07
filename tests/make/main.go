// Command make writes the case files whose expected values references in other runtimes gave: go run ./tests/make
// <dir> writes cases/<file> under dir (go run ./tests/make tests from the repository root to update them).
//
// A reference in another runtime is kept as its output under tests/sources (launchpad docs/platform/gears.md section
// 2.4), each file headed by the reference's name, version, runtime and settings: ICU 78.3 through Node.js 24.21
// (icu/), the opencc 1.4.2 Python package (opencc/), jieba 0.42.1 (jieba/), MeCab 0.996 with mecab-ipadic
// 2.7.0-20070801 (mecab/), lingua-go 1.4.0 as lingua-go.patch changes it (lingua-go/) and pypinyin 0.55.0
// (pypinyin/); their cases have the source reference. The hand cases of normalizeDate (own/) name UTS #35 as theirs;
// those of segmentWords (own/), the contract's unsupported languages, are source reference. No operation echoes a
// field.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/ZhijieGears/lexical/internal/casejson"
)

type m = map[string]any

type file struct {
	name, operation, note string
	vectors               []string
	units                 []unit
	shape                 func(c m) m
}

type unit struct {
	note string
	pick func(c m) bool
}

const tatoeba = "Sentences from Tatoeba (https://tatoeba.org), licensed under CC BY 2.0 FR (https://creativecommons.org/licenses/by/2.0/fr/)."

var files = []file{
	{
		name: "convert-chinese.json", operation: "convertChinese",
		note:    "Expected texts come from the opencc 1.4.2 Python package (OpenCC 1.4.2), with include_tofu_risk_dictionaries=False for font_safe (tests/sources/opencc/convert-chinese.json).",
		vectors: []string{"opencc/convert-chinese.json"},
		units:   []unit{{"s2t (opencc)", first}},
	},
	{
		name: "detect-language.json", operation: "detectLanguage",
		note:    "Expected results are what lingua-go 1.4.0 (https://github.com/pemistahl/lingua-go) gives with its models cut at 4-grams and its unigram counts taken over the languages that have unigram probabilities, as this Gear does (tests/sources/lingua-go). Hand cases, and Tatoeba sentences it identifies correctly. " + tatoeba,
		vectors: []string{"lingua-go/detect-language.json"},
		units:   []unit{{"a Latin-script sentence (lingua, langid)", func(c m) bool { return c["language"] == "en" }}},
	},
	{
		name: "normalize-date.json", operation: "normalizeDate",
		note:    "Hand cases (month and weekday names also without their diacritics), and the full, long, medium and short dates (and year with month) that Intl.DateTimeFormat of Node.js 24 (ICU 78.3, CLDR 48.0) writes for 2026-12-04, 2026-03-07 and 1999-11-30 in 45 locales with the Gregorian calendar (tests/sources/icu/normalize-date.json); two-digit years are read against the reference 2026-12-05.",
		vectors: []string{"own/normalize-date.json", "icu/normalize-date.json"},
		units:   []unit{{"ISO 8601 in en-US (dates)", first}},
	},
	{
		name: "segment-words.json", operation: "segmentWords",
		note:    "Chinese: expected words are what jieba 0.42.1 (jieba.cut, and jieba.posseg.cut with part_of_speech) gives. Japanese: what MeCab 0.996 (fugashi 1.5.2) gives with mecab-ipadic 2.7.0-20070801 (the ipadic 1.0.0 Python package, whose unk.def tags unknown symbols 記号-一般 where the published source has 名詞-サ変接続; the cases follow the source). Hand cases (and languages the contract does not segment), and Chinese and Japanese Tatoeba sentences. " + tatoeba,
		vectors: []string{"jieba/segment-words.json", "mecab/segment-words.json", "own/segment-words.json"},
		units: []unit{
			{"Chinese (jieba-lang-zh)", func(c m) bool { return param(c, "language") == "zh" }},
			{"Japanese (ipadic-lang-ja)", func(c m) bool { return param(c, "language") == "ja" }},
		},
	},
	{
		name: "sort-texts.json", operation: "sortTexts",
		note:    "Expected orders come from Intl.Collator of Node.js 24 (ICU 78.3, CLDR 48) with sensitivity base for primary and accent for secondary, equal texts kept in their order (tests/sources/icu/sort-texts.json, for every tailoring the strings its rules name, tests/sources/icu/sort-tailorings.json), and from Collator.getInstance of ICU4J 78.3 for the -u- keys Intl.Collator does not take (kb, kc, kr, kv, ka; tests/sources/icu/sort-settings.json). The list of 1000 texts is for the performance target.",
		vectors: []string{"icu/sort-texts.json", "icu/sort-tailorings.json", "icu/sort-settings.json"},
		units:   []unit{{"Chinese by pinyin (collation)", first}},
		shape: func(c m) m {
			req := m{"values": c["value"]}
			if p, ok := c["params"].(m); ok {
				for k, v := range p {
					req[k] = v
				}
			}
			return m{"request": req, "order": c["order"]}
		},
	},
	{
		name: "to-pinyin.json", operation: "toPinyin",
		note:    "Chosen syllables agree with pypinyin 0.55.0 (lazy_pinyin, tests/sources/pypinyin/py.py); readings are those of pinyin-data v0.16.1.",
		vectors: []string{"pypinyin/to-pinyin.json"},
		units:   []unit{{"多音字 by their word (pinyin)", first}},
	},
}

func first(m) bool { return true }

func param(c m, k string) any {
	p, _ := c["params"].(m)
	return p[k]
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go run ./tests/make <dir>")
		os.Exit(2)
	}
	if err := run(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func vectors(src *os.Root, name string) ([]any, error) {
	b, err := src.ReadFile(name)
	if err != nil {
		return nil, err
	}
	var v any
	if err := casejson.Decode(b, &v); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if f, ok := v.(m); ok {
		v = f["cases"]
	}
	cases, _ := v.([]any)
	if len(cases) == 0 {
		return nil, fmt.Errorf("%s: no cases", name)
	}
	return cases, nil
}

func run(dir string) error {
	src, err := os.OpenRoot(filepath.Join("tests", "sources"))
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err == nil {
		err = root.MkdirAll("cases", 0o750)
	}
	if err != nil {
		return err
	}
	for _, f := range files {
		var cases []m
		for _, name := range f.vectors {
			vs, err := vectors(src, name)
			if err != nil {
				return err
			}
			for _, x := range vs {
				c, _ := x.(m)
				if f.shape != nil {
					c = f.shape(c)
				}
				if _, ok := c["source"]; !ok {
					c["source"] = "reference"
				}
				cases = append(cases, c)
			}
		}
		for _, u := range f.units {
			marked := false
			for _, c := range cases {
				if u.pick(c) {
					c["note"], marked = u.note, true
					break
				}
			}
			if !marked {
				return fmt.Errorf("%s: no case for %q", f.name, u.note)
			}
		}
		var out bytes.Buffer
		enc := json.NewEncoder(&out)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", " ")
		if err := enc.Encode(m{"operation": f.operation, "note": f.note, "echo": []string{}, "cases": cases}); err != nil {
			return err
		}
		if err := root.WriteFile(filepath.Join("cases", f.name), out.Bytes(), 0o600); err != nil {
			return err
		}
	}
	return nil
}
