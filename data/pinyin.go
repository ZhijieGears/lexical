package data

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/lexical/ops"
)

// pinyin-data (https://github.com/mozillazg/pinyin-data, MIT) lists each
// character's readings, the most common first, as "U+4E2D: zhōng,zhòng  # 中";
// it merges the readings of the Unicode Han Database (Unihan, Unicode License
// v3) with hand corrections. phrase-pinyin-data
// (https://github.com/mozillazg/phrase-pinyin-data, MIT) lists phrases as
// "中国: zhōng guó", one syllable per character, a phrase with several readings
// on several lines; its pinyin.txt leaves out the 汉典 and CC-CEDICT data that
// large_pinyin.txt adds.
const (
	pinyinDataTag       = "v0.16.1"
	phrasePinyinDataTag = "v0.20.1"
)

var pinyinPackage = build.Recipe{
	License: "MIT AND Unicode-3.0",
	Attribution: "pinyin-data " + pinyinDataTag + " and phrase-pinyin-data " + phrasePinyinDataTag +
		", Copyright mozillazg, licensed under the MIT License (https://github.com/mozillazg/pinyin-data, https://github.com/mozillazg/phrase-pinyin-data); " +
		"character readings from the Unicode Han Database (Unihan), Copyright Unicode, Inc., licensed under the Unicode License v3 (https://www.unicode.org/license.txt)",
	Snapshot: true,
	Sources: func(time.Time) map[string]string {
		return map[string]string{
			"pinyin-data.txt":        "https://raw.githubusercontent.com/mozillazg/pinyin-data/" + pinyinDataTag + "/pinyin.txt",
			"phrase-pinyin-data.txt": "https://raw.githubusercontent.com/mozillazg/phrase-pinyin-data/" + phrasePinyinDataTag + "/pinyin.txt",
		}
	},
	Build: buildPinyin,
}

func pinyinLines(sources *os.Root, file string, each func(n int, key, value string) error) error {
	b, err := sources.ReadFile(file)
	if err != nil {
		return err
	}
	for i, line := range strings.Split(string(b), "\n") {
		line, _, _ = strings.Cut(line, "#")
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok || !utf8.ValidString(line) {
			return fmt.Errorf("%s line %d: not a key, a colon and readings", file, i+1)
		}
		if err := each(i+1, strings.TrimSpace(key), strings.TrimSpace(value)); err != nil {
			return fmt.Errorf("%s line %d: %w", file, i+1, err)
		}
	}
	return nil
}

func buildPinyin(sources *os.Root, _ []datapack.Source) (datapack.Meta, []datapack.Row, error) {
	fail := func(err error) (datapack.Meta, []datapack.Row, error) { return datapack.Meta{}, nil, err }
	var rows []datapack.Row
	row := func(text, readings string) {
		rows = append(rows, datapack.Row{From: datapack.OpenFrom, To: datapack.OpenTo, Values: map[string]string{
			"text": text, "readings": readings,
		}})
	}
	seen := map[rune]bool{}
	err := pinyinLines(sources, "pinyin-data.txt", func(_ int, key, value string) error {
		code, err := strconv.ParseUint(strings.TrimPrefix(key, "U+"), 16, 32)
		r := rune(code & 0x1FFFFF)
		if err != nil || !strings.HasPrefix(key, "U+") || code > unicode.MaxRune || !utf8.ValidRune(r) {
			return fmt.Errorf("code point %q", key)
		}
		if seen[r] {
			return fmt.Errorf("%s twice", key)
		}
		seen[r] = true
		var readings []string
		for _, s := range strings.Split(value, ",") {
			if s = strings.TrimSpace(s); s != "" {
				readings = append(readings, s)
			}
		}
		if len(readings) == 0 {
			return fmt.Errorf("%s has no reading", key)
		}
		row(string(r), strings.Join(readings, ","))
		return nil
	})
	if err != nil {
		return fail(err)
	}
	var order []string
	phrases := map[string][]string{}
	err = pinyinLines(sources, "phrase-pinyin-data.txt", func(_ int, key, value string) error {
		syls := strings.Fields(value)
		if len(syls) != utf8.RuneCountInString(key) {
			return fmt.Errorf("%s has %d syllables for %d characters", key, len(syls), utf8.RuneCountInString(key))
		}
		if _, ok := phrases[key]; !ok {
			order = append(order, key)
		}
		phrases[key] = append(phrases[key], strings.Join(syls, " "))
		return nil
	})
	if err != nil {
		return fail(err)
	}
	for _, k := range order {
		row(k, strings.Join(phrases[k], ","))
	}
	return datapack.Meta{Columns: []string{"text", "readings"}, Keys: map[string][]string{}}, rows, nil
}

func PinyinOf(p *datapack.Pack) *ops.Pinyin {
	chars := map[rune][]string{}
	phrases := map[string]string{}
	for r := range p.Rows() {
		text, readings := p.Value(r, "text"), p.Value(r, "readings")
		c, n := utf8.DecodeRuneInString(text)
		if n == len(text) {
			chars[c] = strings.Split(readings, ",")
			continue
		}
		first, _, _ := strings.Cut(readings, ",")
		phrases[text] = first
	}
	return ops.NewPinyin(chars, phrases)
}
