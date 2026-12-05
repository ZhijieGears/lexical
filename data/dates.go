package data

import (
	"archive/tar"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/lexical/ops"
)

// cldr-json (https://github.com/unicode-org/cldr-json, Unicode License v3) publishes CLDR resolved per locale; the
// npm packages cldr-dates-full and cldr-rbnf hold, for each locale, main/<locale>/ca-gregorian.json and
// rbnf/<language>.json.
const cldrJSONVersion = "48.0.0"

var datesPackage = build.Recipe{
	License: "Unicode-3.0",
	Attribution: "Unicode CLDR " + cldrJSONVersion + " (cldr-json), Copyright Unicode, Inc., licensed under the " +
		"Unicode License v3 (https://www.unicode.org/license.txt)",
	Snapshot: true,
	Sources: func(time.Time) map[string]string {
		base := "https://registry.npmjs.org/"
		return map[string]string{
			"cldr-dates-full.tgz": base + "cldr-dates-full/-/cldr-dates-full-" + cldrJSONVersion + ".tgz",
			"cldr-rbnf.tgz":       base + "cldr-rbnf/-/cldr-rbnf-" + cldrJSONVersion + ".tgz",
		}
	},
	Build: buildDates,
}

func tgzFiles(sources *os.Root, file string, keep func(name string) bool) (map[string][]byte, error) {
	f, err := sources.Open(file)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	z, err := gzip.NewReader(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	out := map[string][]byte{}
	t := tar.NewReader(z)
	for {
		h, err := t.Next()
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		if h.Typeflag == tar.TypeReg && keep(h.Name) {
			if out[h.Name], err = io.ReadAll(io.LimitReader(t, 1<<27)); err != nil {
				return nil, fmt.Errorf("%s %s: %w", file, h.Name, err)
			}
		}
	}
}

type cldrPatternItem struct {
	field   byte
	width   int
	literal string
}

// cldrPattern splits a CLDR date pattern into fields and literals (UTS #35 part 4, section 8): ASCII letters are
// fields, text in apostrophes and every other character literal, ” an apostrophe.
func cldrPattern(p string) []cldrPatternItem {
	var items []cldrPatternItem
	lit := func(s string) {
		if n := len(items); n > 0 && items[n-1].field == 0 {
			items[n-1].literal += s
			return
		}
		items = append(items, cldrPatternItem{literal: s})
	}
	for i := 0; i < len(p); {
		c := p[i]
		switch {
		case c == '\'':
			j := i + 1
			var b strings.Builder
			for j < len(p) {
				if p[j] == '\'' {
					if j+1 < len(p) && p[j+1] == '\'' {
						b.WriteByte('\'')
						j += 2
						continue
					}
					break
				}
				b.WriteByte(p[j])
				j++
			}
			if j == i+1 {
				b.WriteByte('\'')
			}
			lit(b.String())
			i = j + 1
		case c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z':
			j := i
			for j < len(p) && p[j] == c {
				j++
			}
			items = append(items, cldrPatternItem{field: c, width: j - i})
			i = j
		default:
			_, n := utf8.DecodeRuneInString(p[i:])
			lit(p[i : i+n])
			i += n
		}
	}
	return items
}

func canonicalWords(s string) []string {
	var out []string
	for _, w := range strings.Fields(ops.CanonicalDateText(s)) {
		if r, _ := utf8.DecodeRuneInString(w); unicode.IsLetter(r) {
			out = append(out, w)
		}
	}
	return out
}

var (
	rbnfOrdinalForms = lazyRegexp{expr: `\{([^{}]*)\}`}
	rbnfSubstitution = lazyRegexp{expr: `=[^=]*=|[←→]+|;`}
)

// ordinalSuffixes reads, in CLDR 48.0 RBNF files, the suffixes of the digit ordinal rules (%digits-ordinal…, and the %%dord… sets they use)
// of a CLDR RBNF file: 4th, 1er, 1.º.
func ordinalSuffixes(file []byte) ([]string, error) {
	var f struct {
		RBNF struct {
			RBNF struct {
				OrdinalRules map[string]json.RawMessage `json:"OrdinalRules"`
			} `json:"rbnf"`
		} `json:"rbnf"`
	}
	if err := json.Unmarshal(file, &f); err != nil {
		return nil, err
	}
	var out []string
	for name, raw := range f.RBNF.RBNF.OrdinalRules {
		if !strings.HasPrefix(name, "%digits-ordinal") && !strings.HasPrefix(name, "%%dord") {
			continue
		}
		var rules [][2]string
		if err := json.Unmarshal(raw, &rules); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		for _, r := range rules {
			text := r[1]
			if strings.Contains(text, "$(ordinal,") {
				for _, m := range rbnfOrdinalForms.get().FindAllStringSubmatch(text, -1) {
					out = append(out, canonicalWords(m[1])...)
				}
				continue
			}
			out = append(out, canonicalWords(rbnfSubstitution.get().ReplaceAllString(text, ""))...)
		}
	}
	return out, nil
}

type cldrGregorian struct {
	Months         map[string]map[string]map[string]string `json:"months"`
	Days           map[string]map[string]map[string]string `json:"days"`
	Eras           map[string]map[string]string            `json:"eras"`
	DateFormats    map[string]cldrFormat                   `json:"dateFormats"`
	DateTimeFormat struct {
		AvailableFormats map[string]string `json:"availableFormats"`
	} `json:"dateTimeFormats"`
}

// cldrFormat: CLDR 48.0 cldr-json writes a pattern as a string or, with a numbering system for a field, as {"_value": pattern}.
type cldrFormat string

func (f *cldrFormat) UnmarshalJSON(b []byte) error {
	var s string
	if json.Unmarshal(b, &s) == nil {
		*f = cldrFormat(s)
		return nil
	}
	var o struct {
		Value string `json:"_value"`
	}
	if err := json.Unmarshal(b, &o); err != nil || o.Value == "" {
		return fmt.Errorf("date format %s", b)
	}
	*f = cldrFormat(o.Value)
	return nil
}

var dateSkeleton = lazyRegexp{expr: `^[yMLdE]+$`}

func localeDates(g cldrGregorian, ordinals []string) (ops.DateLocaleData, error) {
	d := ops.DateLocaleData{Months: map[string]int{}, Labels: map[string]byte{}, Ignore: map[string]bool{}}
	clash := map[string]bool{}
	for _, ctx := range []string{"format", "stand-alone"} {
		for _, width := range []string{"abbreviated", "wide"} {
			for n, name := range g.Months[ctx][width] {
				m, err := strconv.Atoi(n)
				if err != nil || m < 1 || m > 12 {
					return d, fmt.Errorf("month %q", n)
				}
				t := ops.CanonicalDateText(name)
				if old, ok := d.Months[t]; ok && old != m {
					clash[t] = true
				}
				d.Months[t] = m
			}
		}
		for _, width := range []string{"abbreviated", "short", "wide"} {
			for _, name := range g.Days[ctx][width] {
				d.Ignore[ops.CanonicalDateText(name)] = true
			}
		}
	}
	// CLDR 48.0: the era of the years from 1 (key 1, and its -alt- variants), as in "4 ธันวาคม ค.ศ. 2026"; years before it
	// are not read.
	for _, width := range []string{"eraAbbr", "eraNames"} {
		for k, name := range g.Eras[width] {
			if k == "1" || strings.HasPrefix(k, "1-") {
				for _, w := range canonicalWords(name) {
					d.Ignore[w] = true
				}
			}
		}
	}
	for t := range clash {
		delete(d.Months, t)
	}
	prefixed := map[string]int{}
	short, ok := g.DateFormats["short"]
	if !ok {
		return d, errors.New("no short date format")
	}
	for _, it := range cldrPattern(string(short)) {
		f := it.field
		if f == 'L' {
			f = 'M'
		}
		if (f == 'y' || f == 'M' || f == 'd') && !strings.ContainsRune(d.Order, rune(f)) {
			d.Order += string(f)
		}
	}
	if len(d.Order) != 3 {
		return d, fmt.Errorf("short date format %q has not y, M and d", short)
	}
	var patterns []string
	for _, p := range g.DateFormats {
		patterns = append(patterns, string(p))
	}
	for k, p := range g.DateTimeFormat.AvailableFormats {
		if dateSkeleton.get().MatchString(strings.Split(k, "-")[0]) {
			patterns = append(patterns, p)
		}
	}
	labelClash := map[string]bool{}
	for _, p := range patterns {
		items := cldrPattern(p)
		for i, it := range items {
			if it.field == 0 {
				for _, w := range canonicalWords(it.literal) {
					d.Ignore[w] = true
				}
				continue
			}
			f := it.field
			if f == 'L' {
				f = 'M'
			}
			if f == 'M' && it.width >= 3 && i > 0 {
				// CLDR 48.0 patterns write a word onto the month name, as Hebrew's ב in "4 בדצמבר 2026".
				words := strings.Fields(ops.CanonicalDateText(items[i-1].literal))
				last, _ := utf8.DecodeLastRuneInString(items[i-1].literal)
				if len(words) > 0 && unicode.IsLetter(last) {
					for name, m := range d.Months {
						prefixed[words[len(words)-1]+name] = m
					}
				}
			}
			if f != 'y' && (f != 'M' && f != 'd' || it.width > 2) || i+1 == len(items) || items[i+1].field != 0 {
				continue
			}
			first, _ := utf8.DecodeRuneInString(items[i+1].literal)
			if !unicode.IsLetter(first) {
				continue
			}
			label := strings.Fields(ops.CanonicalDateText(items[i+1].literal))[0]
			if old, ok := d.Labels[label]; ok && old != f {
				labelClash[label] = true
			}
			d.Labels[label] = f
		}
	}
	for t, m := range prefixed {
		if _, ok := d.Months[t]; !ok {
			d.Months[t] = m
		}
	}
	for t := range labelClash {
		delete(d.Labels, t)
	}
	for _, w := range ordinals {
		d.Ignore[w] = true
	}
	return d, nil
}

func buildDates(sources *os.Root, _ []datapack.Source) (datapack.Meta, []datapack.Row, error) {
	fail := func(err error) (datapack.Meta, []datapack.Row, error) { return datapack.Meta{}, nil, err }
	calendars, err := tgzFiles(sources, "cldr-dates-full.tgz", func(n string) bool { return path.Base(n) == "ca-gregorian.json" })
	if err != nil {
		return fail(err)
	}
	rbnf, err := tgzFiles(sources, "cldr-rbnf.tgz", func(n string) bool {
		return path.Dir(n) == "package/rbnf" && path.Ext(n) == ".json"
	})
	if err != nil {
		return fail(err)
	}
	var names []string
	for n := range calendars {
		names = append(names, n)
	}
	slices.Sort(names)
	var rows []datapack.Row
	for _, n := range names {
		locale := path.Base(path.Dir(n))
		var f struct {
			Main map[string]struct {
				Dates struct {
					Calendars struct {
						Gregorian cldrGregorian `json:"gregorian"`
					} `json:"calendars"`
				} `json:"dates"`
			} `json:"main"`
		}
		if err := json.Unmarshal(calendars[n], &f); err != nil {
			return fail(fmt.Errorf("%s: %w", n, err))
		}
		var ordinals []string
		for l := locale; l != ""; {
			if b, ok := rbnf["package/rbnf/"+l+".json"]; ok {
				if ordinals, err = ordinalSuffixes(b); err != nil {
					return fail(fmt.Errorf("rbnf %s: %w", l, err))
				}
				break
			}
			k := strings.LastIndexByte(l, '-')
			if k < 0 {
				break
			}
			l = l[:k]
		}
		d, err := localeDates(f.Main[locale].Dates.Calendars.Gregorian, ordinals)
		if err != nil {
			return fail(fmt.Errorf("%s: %w", locale, err))
		}
		rows = append(rows, datapack.Row{From: datapack.OpenFrom, To: datapack.OpenTo, Values: map[string]string{
			"locale": locale, "order": d.Order,
			"months": joinMap(d.Months, strconv.Itoa),
			"labels": joinMap(d.Labels, func(f byte) string { return string(f) }),
			"ignore": joinMap(d.Ignore, func(bool) string { return "" }),
		}})
	}
	if len(rows) == 0 {
		return fail(errors.New("no ca-gregorian.json in cldr-dates-full.tgz"))
	}
	return datapack.Meta{Columns: []string{"locale", "order", "months", "labels", "ignore"}, Keys: map[string][]string{}}, rows, nil
}

func joinMap[V any](m map[string]V, f func(V) string) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	var b strings.Builder
	for _, k := range keys {
		b.WriteString(k)
		b.WriteByte('\t')
		b.WriteString(f(m[k]))
		b.WriteByte('\n')
	}
	return b.String()
}

func splitMap(s string, each func(k, v string)) {
	for line := range strings.Lines(s) {
		k, v, _ := strings.Cut(strings.TrimSuffix(line, "\n"), "\t")
		each(k, v)
	}
}

func DatesOf(packs ...*datapack.Pack) *ops.Dates {
	locales := map[string]func() ops.DateLocaleData{}
	for _, p := range packs {
		for r := range p.Rows() {
			locales[p.Value(r, "locale")] = func() ops.DateLocaleData {
				d := ops.DateLocaleData{
					Order: p.Value(r, "order"), Months: map[string]int{}, Labels: map[string]byte{}, Ignore: map[string]bool{},
				}
				splitMap(p.Value(r, "months"), func(k, v string) { d.Months[k], _ = strconv.Atoi(v) })
				splitMap(p.Value(r, "labels"), func(k, v string) { d.Labels[k] = v[0] })
				splitMap(p.Value(r, "ignore"), func(k, _ string) { d.Ignore[k] = true })
				return d
			}
		}
	}
	return ops.NewDates(locales)
}

func datesUnits() []string {
	out := []string{datapack.CommonUnit}
	for _, l := range datesLanguages {
		out = append(out, datapack.LangUnit+l)
	}
	return out
}

// datesSplit puts each locale in the package of its language and root (und), where every locale ends, in the common
// package; cldr-json 48.0.0 gives every locale resolved, so a language's package needs no other language's locales.
func datesSplit(rows []datapack.Row) (map[string][]datapack.Row, error) {
	out := map[string][]datapack.Row{}
	for _, r := range rows {
		unit := datapack.CommonUnit
		if l, _, _ := strings.Cut(r.Values["locale"], "-"); l != "und" {
			if !slices.Contains(datesLanguages, l) {
				return nil, fmt.Errorf("locale %s: its language is not in datesLanguages", r.Values["locale"])
			}
			unit = datapack.LangUnit + l
		}
		out[unit] = append(out[unit], r)
	}
	return out, nil
}
