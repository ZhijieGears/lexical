package data

import (
	"encoding/xml"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/lexical/ops"
)

// CLDR (https://github.com/unicode-org/cldr, Unicode License v3) publishes the root collation as
// common/uca/FractionalUCA.txt, the table ICU builds its root collator from: "code points; [p, s, t]... # Script
// Category ..." with weights as hex bytes, [U+XXXX] for the implicit weight of an ideograph, "prefix | text" for
// prefixes, FDD1 lines marking the first primary of each reordering group and [settings] lines. Tailorings are
// common/collation/<locale>.xml, rules in <collation type=...><cr>; common/supplemental/supplementalData.xml lists
// the collation parents that differ from truncation (<parentLocales component="collations">). The list below is
// the release-48 common/collation directory.
const cldrTag = "release-48"

var cldrCollationLocales = []string{
	"aa", "af", "am", "ar", "as", "az", "bal", "bal_Latn", "be", "bg", "blo", "bn",
	"bo", "br", "bs", "bs_Cyrl", "ca", "ceb", "chr", "cs", "cu", "cy", "da", "de",
	"de_AT", "dsb", "dz", "ee", "el", "en", "en_US", "en_US_POSIX", "eo", "es", "et", "fa",
	"fa_AF", "ff", "ff_Adlm", "fi", "fil", "fo", "fr", "fr_CA", "fy", "ga", "gl", "gu",
	"ha", "haw", "he", "hi", "hr", "hsb", "hu", "hy", "id", "ig", "is", "it",
	"ja", "ka", "kk", "kk_Arab", "kl", "km", "kn", "ko", "kok", "ku", "ky", "lb",
	"lij", "lkt", "ln", "lo", "lt", "lv", "mk", "ml", "mn", "mr", "ms", "mt",
	"my", "nb", "ne", "nl", "nn", "no", "nso", "om", "or", "pa", "pl", "ps",
	"pt", "ro", "root", "ru", "sa", "se", "sgs", "si", "sk", "sl", "smn", "sq",
	"sr", "sr_Latn", "ssy", "st", "sv", "sw", "ta", "te", "th", "tk", "tn", "to",
	"tr", "ug", "uk", "ur", "uz", "vi", "vo", "wae", "wo", "xh", "yi", "yo",
	"zh", "zh_Hant", "zu",
}

var collationPackage = build.Recipe{
	License: "Unicode-3.0",
	Attribution: "Unicode CLDR " + strings.TrimPrefix(cldrTag, "release-") +
		" root collation (FractionalUCA.txt) and collation tailorings, Copyright Unicode, Inc., licensed under the Unicode License v3 (https://www.unicode.org/license.txt)",
	Snapshot: true,
	Sources: func(time.Time) map[string]string {
		base := "https://raw.githubusercontent.com/unicode-org/cldr/" + cldrTag + "/common/"
		out := map[string]string{
			"FractionalUCA.txt":    base + "uca/FractionalUCA.txt",
			"supplementalData.xml": base + "supplemental/supplementalData.xml",
		}
		for _, l := range cldrCollationLocales {
			out["collation-"+l+".xml"] = base + "collation/" + l + ".xml"
		}
		return out
	},
	Build: buildCollation,
}

var (
	ceBracket = lazyRegexp{expr: `\[([^\]]*)\]`}
	parentRe  = lazyRegexp{expr: `<parentLocale parent="([^"]+)" locales="([^"]+)"`}
)

func hexWeight(field string, width int) (uint64, error) {
	var w uint64
	bs := strings.Fields(field)
	if len(bs) > width {
		return 0, fmt.Errorf("weight %q longer than %d bytes", field, width)
	}
	for i, b := range bs {
		v, err := strconv.ParseUint(b, 16, 8)
		if err != nil {
			return 0, fmt.Errorf("weight %q", field)
		}
		w |= v << (8 * (width - 1 - i))
	}
	return w, nil
}

func codePoints(s string) (string, error) {
	var sb strings.Builder
	for _, f := range strings.Fields(s) {
		v, err := strconv.ParseUint(f, 16, 32)
		r := rune(v & 0x1FFFFF)
		if err != nil || !utf8.ValidRune(r) {
			return "", fmt.Errorf("code point %q", f)
		}
		sb.WriteRune(r)
	}
	return sb.String(), nil
}

type fractionalLine struct {
	prefix, text string
	ces          []uint64
	script, gc   string
	comment      string
}

func parseFractionalCEs(body string, d *ops.CollationData) ([]uint64, error) {
	var ces []uint64
	for _, m := range ceBracket.get().FindAllStringSubmatch(body, -1) {
		parts := strings.Split(m[1], ",")
		for i := range parts {
			parts[i] = strings.TrimSpace(parts[i])
		}
		if strings.HasPrefix(parts[0], "U+") {
			v, err := strconv.ParseUint(parts[0][2:], 16, 32)
			if err != nil {
				return nil, fmt.Errorf("ideograph %q", parts[0])
			}
			p, ok := d.HanPrimaryOf(rune(v & 0x1FFFFF))
			if !ok {
				return nil, fmt.Errorf("%s is not a unified ideograph", parts[0])
			}
			s, t := uint64(0x05), uint64(0x05)
			if len(parts) == 2 {
				t, err = strconv.ParseUint(parts[1], 16, 8)
			} else if len(parts) == 3 {
				if s, err = strconv.ParseUint(parts[1], 16, 8); err == nil {
					t, err = strconv.ParseUint(parts[2], 16, 8)
				}
			}
			if err != nil || len(parts) > 3 {
				return nil, fmt.Errorf("collation element %q", m[0])
			}
			ces = append(ces, uint64(p)<<32|s<<24|t<<8)
			continue
		}
		if len(parts) != 3 {
			return nil, fmt.Errorf("collation element %q", m[0])
		}
		p, err := hexWeight(parts[0], 4)
		if err != nil {
			return nil, err
		}
		s, err := hexWeight(parts[1], 2)
		if err != nil {
			return nil, err
		}
		t, err := hexWeight(parts[2], 2)
		if err != nil {
			return nil, err
		}
		ces = append(ces, p<<32|s<<16|t)
	}
	if len(ces) == 0 {
		return nil, fmt.Errorf("no collation elements")
	}
	return ces, nil
}

func isScriptCode(s string) bool {
	return len(s) == 4 && s[0] >= 'A' && s[0] <= 'Z' && strings.ToLower(s[1:]) == s[1:]
}

func buildCollation(sources *os.Root, _ []datapack.Source) (datapack.Meta, []datapack.Row, error) {
	d, err := collationData(sources)
	if err != nil {
		return datapack.Meta{}, nil, err
	}
	c, err := ops.NewCollation(d)
	if err != nil {
		return datapack.Meta{}, nil, err
	}
	if err := c.Check(); err != nil {
		return datapack.Meta{}, nil, err
	}
	return datapack.Meta{Columns: []string{"kind", "key", "value"}, Keys: map[string][]string{}}, collationRows(d), nil
}

func collationData(sources *os.Root) (ops.CollationData, error) {
	d, err := parseFractionalUCA(sources)
	if err != nil {
		return d, fmt.Errorf("FractionalUCA.txt: %w", err)
	}
	d.Rules, d.Defaults, d.Parents = map[string]string{}, map[string]string{}, map[string]string{}
	for _, l := range cldrCollationLocales {
		if err := parseCollationXML(sources, l, &d); err != nil {
			return d, fmt.Errorf("collation %s: %w", l, err)
		}
	}
	b, err := sources.ReadFile("supplementalData.xml")
	if err != nil {
		return d, err
	}
	s := string(b)
	start := strings.Index(s, `<parentLocales component="collations">`)
	if start < 0 {
		return d, fmt.Errorf("supplementalData.xml has no collation parents")
	}
	end := strings.Index(s[start:], "</parentLocales>")
	for _, m := range parentRe.get().FindAllStringSubmatch(s[start:start+end], -1) {
		for _, l := range strings.Fields(m[2]) {
			d.Parents[l] = m[1]
		}
	}
	return d, nil
}

func parseFractionalUCA(sources *os.Root) (ops.CollationData, error) {
	d := ops.CollationData{Digits: map[rune]uint8{}}
	b, err := sources.ReadFile("FractionalUCA.txt")
	if err != nil {
		return d, err
	}
	lines := strings.Split(string(b), "\n")
	topByte := map[uint32][]string{}
	type boundary struct {
		start, first uint32
		name         string
	}
	var boundaries []boundary
	var parsed []fractionalLine
	fixed := map[string]uint32{}
	// FractionalUCA.txt of CLDR 48.0 lists the ideographs in radical-stroke order in its [radical N=...:chars] lines,
	// ranges written "X-Y"; [U+XXXX] weights need them first.
	for _, line := range lines {
		if !strings.HasPrefix(line, "[radical ") || strings.HasPrefix(line, "[radical end") {
			continue
		}
		_, chars, ok := strings.Cut(strings.TrimSuffix(strings.TrimSpace(line), "]"), ":")
		if !ok {
			return d, fmt.Errorf("radical line %q", line)
		}
		rs := []rune(chars)
		for i := 0; i < len(rs); i++ {
			first, last := rs[i], rs[i]
			if i+2 < len(rs) && rs[i+1] == '-' {
				last = rs[i+2]
				i += 2
			}
			d.Han = append(d.Han, [2]rune{first, last})
		}
	}
	if len(d.Han) == 0 {
		return d, fmt.Errorf("no [radical] lines")
	}
	for n, line := range lines {
		body, comment, _ := strings.Cut(line, "#")
		body = strings.TrimSpace(body)
		if body == "" {
			continue
		}
		if strings.HasPrefix(body, "[") {
			f := strings.Fields(strings.Trim(body, "[]"))
			switch {
			case len(f) >= 2 && f[0] == "top_byte":
				v, err := strconv.ParseUint(f[1], 16, 8)
				if err != nil {
					return d, fmt.Errorf("line %d: top byte %q", n+1, f[1])
				}
				topByte[uint32(v)] = f[2:]
			case len(f) >= 2 && f[0] == "fixed":
				v, err := strconv.ParseUint(f[len(f)-1], 16, 8)
				if err != nil {
					return d, fmt.Errorf("line %d: fixed byte", n+1)
				}
				fixed[strings.Join(f[1:len(f)-1], " ")] = uint32(v)
			}
			continue
		}
		key, ceText, ok := strings.Cut(body, ";")
		if !ok {
			return d, fmt.Errorf("line %d: no ';'", n+1)
		}
		ces, err := parseFractionalCEs(ceText, &d)
		if err != nil {
			return d, fmt.Errorf("line %d: %w", n+1, err)
		}
		prefixHex, textHex, hasPrefix := strings.Cut(key, "|")
		if !hasPrefix {
			textHex, prefixHex = prefixHex, ""
		}
		text, err := codePoints(textHex)
		if err != nil {
			return d, fmt.Errorf("line %d: %w", n+1, err)
		}
		prefix, err := codePoints(prefixHex)
		if err != nil {
			return d, fmt.Errorf("line %d: %w", n+1, err)
		}
		cmt := strings.Fields(comment)
		l := fractionalLine{prefix: prefix, text: text, ces: ces, comment: strings.TrimSpace(comment)}
		if len(cmt) >= 2 {
			l.script, l.gc = cmt[0], cmt[1]
		}
		first, _ := utf8.DecodeRuneInString(text)
		switch first {
		case 0xfdd1:
			name := strings.Fields(l.comment)
			if len(name) == 0 {
				return d, fmt.Errorf("line %d: boundary without a name", n+1)
			}
			first := uint32(ces[0] >> 32)
			p := first
			if strings.Contains(l.comment, "starts new lead byte") || name[0] == "unassigned" {
				p &= 0xff000000
			} else {
				p &= 0xffff0000
			}
			// In FractionalUCA.txt of CLDR 48.0 Hiragana and Katakana share a first primary; ICU 78.1 makes them one
			// reordering group.
			if !slices.ContainsFunc(boundaries, func(b boundary) bool { return b.first == first }) {
				boundaries = append(boundaries, boundary{p, first, name[0]})
			}
		case 0xfdd0:
			if strings.Contains(l.comment, "lead byte for numeric sorting") {
				d.NumericPrimary = uint32(ces[0] >> 32)
			}
			d.Unmapped = append(d.Unmapped, ces)
			continue
		}
		parsed = append(parsed, l)
	}
	for k, want := range map[string]*uint32{
		"last secondary common byte":     &d.LastCommonSecondary,
		"first ignorable secondary byte": &d.SecondaryBoundary,
		"first ignorable tertiary byte":  &d.TertiaryBoundary,
	} {
		v, ok := fixed[k]
		if !ok {
			return d, fmt.Errorf("no [fixed %s]", k)
		}
		*want = v << 8
	}
	if d.NumericPrimary == 0 {
		return d, fmt.Errorf("no lead byte for numeric sorting")
	}
	special := map[string]string{
		"SPACE": "space", "PUNCTUATION": "punct", "SYMBOL": "symbol", "CURRENCY": "currency", "DIGIT": "digit",
	}
	slices.SortFunc(boundaries, func(a, b boundary) int { return int(int64(a.start) - int64(b.start)) })
	if len(boundaries) == 0 || boundaries[len(boundaries)-1].name != "unassigned" {
		return d, fmt.Errorf("no boundary for the unassigned code points")
	}
	group := func(p uint32) int {
		i, _ := slices.BinarySearchFunc(boundaries, p, func(b boundary, p uint32) int {
			if b.start <= p {
				return -1
			}
			return 1
		})
		return i - 1
	}
	codes := make([][]string, len(boundaries))
	for i, b := range boundaries {
		if s, ok := special[b.name]; ok {
			codes[i] = []string{s}
		}
	}
	var digits []rune
	for _, l := range parsed {
		d.Mappings = append(d.Mappings, ops.CollationMapping{Prefix: l.prefix, Text: l.text, CEs: l.ces})
		if utf8.RuneCountInString(l.text) != 1 || l.prefix != "" {
			continue
		}
		r, _ := utf8.DecodeRuneInString(l.text)
		if l.gc == "Nd" {
			digits = append(digits, r)
		}
		if !isScriptCode(l.script) || l.script == "Zyyy" || l.script == "Zinh" || l.script == "Zzzz" {
			continue
		}
		for _, ce := range l.ces {
			if p := uint32(ce >> 32); p != 0 {
				if g := group(p); g >= 0 && g < len(boundaries)-1 && special[boundaries[g].name] == "" {
					if !slices.Contains(codes[g], l.script) {
						codes[g] = append(codes[g], l.script)
					}
				}
				break
			}
		}
	}
	for lead, list := range topByte {
		lo, hi := lead<<24, (lead+1)<<24-1
		g := group(lo)
		if g < 0 || g >= len(boundaries)-1 || group(hi) != g || special[boundaries[g].name] != "" {
			continue
		}
		for _, code := range list {
			if isScriptCode(code) && !slices.Contains(codes[g], code) {
				codes[g] = append(codes[g], code)
			}
		}
	}
	for i, b := range boundaries {
		if i < len(boundaries)-1 && len(codes[i]) == 0 {
			return d, fmt.Errorf("group %s has no reorder code", b.name)
		}
		slices.Sort(codes[i])
		d.Groups = append(d.Groups, ops.CollationGroup{Start: b.start, Codes: codes[i]})
	}
	slices.Sort(digits)
	for i, r := range digits {
		start := i
		for start > 0 && digits[start-1] == digits[start]-1 {
			start--
		}
		d.Digits[r] = uint8((r - digits[start]) % 10) //nolint:gosec // r >= digits[start]
	}
	return d, nil
}

type ldmlCollations struct {
	Collations struct {
		Default string `xml:"defaultCollation"`
		List    []struct {
			Type  string `xml:"type,attr"`
			Alt   string `xml:"alt,attr"`
			Draft string `xml:"draft,attr"`
			Rules string `xml:"cr"`
		} `xml:"collation"`
	} `xml:"collations"`
}

func parseCollationXML(sources *os.Root, locale string, d *ops.CollationData) error {
	b, err := sources.ReadFile("collation-" + locale + ".xml")
	if err != nil {
		return err
	}
	var x ldmlCollations
	if err := xml.Unmarshal(b, &x); err != nil {
		return err
	}
	if x.Collations.Default != "" {
		d.Defaults[locale] = x.Collations.Default
	}
	for _, c := range x.Collations.List {
		// CLDR marks data that is not yet fit for use as draft unconfirmed or provisional (UTS #35 part 1,
		// section 5.12); alternatives (alt) are not the default data.
		if c.Alt != "" || c.Draft == "unconfirmed" || c.Draft == "provisional" {
			continue
		}
		k := locale + "/" + c.Type
		if _, dup := d.Rules[k]; dup {
			return fmt.Errorf("type %s twice", c.Type)
		}
		d.Rules[k] = c.Rules
	}
	return nil
}

func ceHex(ces []uint64) string {
	parts := make([]string, len(ces))
	for i, ce := range ces {
		parts[i] = fmt.Sprintf("%016X", ce)
	}
	return strings.Join(parts, " ")
}

func collationRows(d ops.CollationData) []datapack.Row {
	var rows []datapack.Row
	row := func(kind, key, value string) {
		rows = append(rows, datapack.Row{From: datapack.OpenFrom, To: datapack.OpenTo, Values: map[string]string{
			"kind": kind, "key": key, "value": value,
		}})
	}
	hexOf := func(s string) string {
		var parts []string
		for _, r := range s {
			parts = append(parts, fmt.Sprintf("%04X", r))
		}
		return strings.Join(parts, " ")
	}
	for _, m := range d.Mappings {
		key := hexOf(m.Text)
		if m.Prefix != "" {
			key = hexOf(m.Prefix) + "|" + key
		}
		row("ce", key, ceHex(m.CEs))
	}
	for _, ces := range d.Unmapped {
		row("unmapped", "", ceHex(ces))
	}
	var han []string
	for _, r := range d.Han {
		han = append(han, fmt.Sprintf("%04X-%04X", r[0], r[1]))
	}
	row("han", "", strings.Join(han, " "))
	var digits []rune
	for r := range d.Digits {
		digits = append(digits, r)
	}
	slices.Sort(digits)
	for _, r := range digits {
		row("digit", fmt.Sprintf("%04X", r), strconv.Itoa(int(d.Digits[r])))
	}
	for _, g := range d.Groups {
		row("group", fmt.Sprintf("%08X", g.Start), strings.Join(g.Codes, " "))
	}
	row("fixed", "numeric", fmt.Sprintf("%08X", d.NumericPrimary))
	row("fixed", "lastCommonSecondary", fmt.Sprintf("%04X", d.LastCommonSecondary))
	row("fixed", "secondaryBoundary", fmt.Sprintf("%04X", d.SecondaryBoundary))
	row("fixed", "tertiaryBoundary", fmt.Sprintf("%04X", d.TertiaryBoundary))
	for _, k := range sortedKeys(d.Rules) {
		row("rules", k, d.Rules[k])
	}
	for _, k := range sortedKeys(d.Defaults) {
		row("default", k, d.Defaults[k])
	}
	for _, k := range sortedKeys(d.Parents) {
		row("parent", k, d.Parents[k])
	}
	return rows
}

func sortedKeys(m map[string]string) []string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	slices.Sort(ks)
	return ks
}

func newCollationData() ops.CollationData {
	return ops.CollationData{
		Digits: map[rune]uint8{}, Rules: map[string]string{}, Defaults: map[string]string{}, Parents: map[string]string{},
	}
}

func CollationOf(common *datapack.Pack, langs ...*datapack.Pack) (*ops.Collation, error) {
	d := newCollationData()
	if err := readCollation(common, &d); err != nil {
		return nil, err
	}
	slices.SortFunc(d.Groups, func(a, b ops.CollationGroup) int { return int(int64(a.Start) - int64(b.Start)) })
	c, err := ops.NewCollation(d)
	if err != nil || len(langs) == 0 {
		return c, err
	}
	return CollationWith(c, langs...)
}

func CollationWith(c *ops.Collation, langs ...*datapack.Pack) (*ops.Collation, error) {
	d := newCollationData()
	for _, p := range langs {
		if err := readCollation(p, &d); err != nil {
			return nil, err
		}
	}
	return c.With(d), nil
}

func readCollation(p *datapack.Pack, d *ops.CollationData) error {
	parseCEs := func(s string) ([]uint64, error) {
		var ces []uint64
		for _, f := range strings.Fields(s) {
			v, err := strconv.ParseUint(f, 16, 64)
			if err != nil {
				return nil, fmt.Errorf("collation element %q", f)
			}
			ces = append(ces, v)
		}
		return ces, nil
	}
	hex32 := func(s string) (uint32, error) {
		v, err := strconv.ParseUint(s, 16, 32)
		return uint32(v), err
	}
	for r := range p.Rows() {
		kind, key, value := p.Value(r, "kind"), p.Value(r, "key"), p.Value(r, "value")
		var err error
		switch kind {
		case "ce":
			prefixHex, textHex, found := strings.Cut(key, "|")
			if !found {
				textHex, prefixHex = prefixHex, ""
			}
			var m ops.CollationMapping
			if m.Text, err = codePoints(textHex); err == nil {
				if m.Prefix, err = codePoints(prefixHex); err == nil {
					m.CEs, err = parseCEs(value)
				}
			}
			d.Mappings = append(d.Mappings, m)
		case "unmapped":
			var ces []uint64
			ces, err = parseCEs(value)
			d.Unmapped = append(d.Unmapped, ces)
		case "han":
			for _, f := range strings.Fields(value) {
				a, z, _ := strings.Cut(f, "-")
				var x, y uint32
				if x, err = hex32(a); err == nil {
					y, err = hex32(z)
				}
				d.Han = append(d.Han, [2]rune{rune(x & 0x1FFFFF), rune(y & 0x1FFFFF)})
			}
		case "digit":
			var c uint32
			var v int
			if c, err = hex32(key); err == nil {
				v, err = strconv.Atoi(value)
			}
			d.Digits[rune(c&0x1FFFFF)] = uint8(v & 0xff)
		case "group":
			var start uint32
			start, err = hex32(key)
			d.Groups = append(d.Groups, ops.CollationGroup{Start: start, Codes: strings.Fields(value)})
		case "fixed":
			var v uint32
			v, err = hex32(value)
			switch key {
			case "numeric":
				d.NumericPrimary = v
			case "lastCommonSecondary":
				d.LastCommonSecondary = v
			case "secondaryBoundary":
				d.SecondaryBoundary = v
			case "tertiaryBoundary":
				d.TertiaryBoundary = v
			}
		case "rules":
			d.Rules[key] = value
		case "default":
			d.Defaults[key] = value
		case "parent":
			d.Parents[key] = value
		}
		if err != nil {
			return fmt.Errorf("collation row %s %q: %w", kind, key, err)
		}
	}
	return nil
}

func collationLanguage(locale string) string {
	l, _, _ := strings.Cut(locale, "_")
	return l
}

// collationLanguages are the languages with collation rows in CLDR 48.0: a locale with rules (collation files
// without one, such as it, or with only draft ones, such as bal, sort by root), a default type or a collation parent
// (supplementalData.xml: yue under zh_Hant and zh_Hans). collationSplit fails when the build gives another set.
var collationLanguages = []string{
	"aa", "af", "am", "ar", "as", "az", "be", "bg", "blo", "bn", "bo", "br", "bs", "ca", "ceb", "chr", "cs",
	"cu", "cy", "da", "de", "dsb", "ee", "el", "en", "eo", "es", "et", "fa", "ff", "fi", "fil", "fo", "fr",
	"fy", "gl", "gu", "ha", "haw", "he", "hi", "hr", "hsb", "hu", "hy", "ig", "is", "ja", "ka", "kk", "kl",
	"km", "kn", "ko", "kok", "ku", "ky", "lkt", "ln", "lo", "lt", "lv", "mk", "ml", "mn", "mr", "mt", "my",
	"ne", "no", "nso", "om", "or", "pa", "pl", "ps", "ro", "ru", "se", "sgs", "si", "sk", "sl", "smn", "sq",
	"sr", "ssy", "sv", "ta", "te", "th", "tk", "tn", "to", "tr", "ug", "uk", "ur", "uz", "vi", "vo", "wo", "yi",
	"yo", "yue", "zh",
}

func collationUnits() []string {
	out := []string{datapack.CommonUnit}
	for _, l := range collationLanguages {
		out = append(out, datapack.LangUnit+l)
	}
	return out
}

// collationSplit puts the root collation and root's rules in the common package and the rules, defaults and parents
// of a language's locales in its package, together with those of the locales they import, name as parent or truncate
// to, which may be another language's (CLDR 48.0: bs imports hr, fa_AF imports ps).
func collationSplit(rows []datapack.Row) (map[string][]datapack.Row, error) {
	out := map[string][]datapack.Row{}
	byLocale := map[string][]datapack.Row{}
	needs := map[string][]string{}
	for _, r := range rows {
		kind, key, value := r.Values["kind"], r.Values["key"], r.Values["value"]
		var locale string
		switch kind {
		case "rules":
			locale, _, _ = strings.Cut(key, "/")
			needs[locale] = append(needs[locale], ops.CollationImports(value)...)
		case "default":
			locale = key
		case "parent":
			locale = key
			needs[locale] = append(needs[locale], value)
		}
		if locale == "" || locale == "root" {
			out[datapack.CommonUnit] = append(out[datapack.CommonUnit], r)
			continue
		}
		byLocale[locale] = append(byLocale[locale], r)
	}
	var langs []string
	for l := range byLocale {
		langs = append(langs, collationLanguage(l))
	}
	slices.Sort(langs)
	if langs = slices.Compact(langs); !slices.Equal(langs, collationLanguages) {
		return nil, fmt.Errorf("the collation rows have the languages %q, not collationLanguages", langs)
	}
	units := collationUnits()
	for _, unit := range units[1:] {
		lang := strings.TrimPrefix(unit, datapack.LangUnit)
		var todo []string
		for l := range byLocale {
			if collationLanguage(l) == lang {
				todo = append(todo, l)
			}
		}
		seen := map[string]bool{}
		for len(todo) > 0 {
			l := todo[len(todo)-1]
			todo = todo[:len(todo)-1]
			if seen[l] || l == "root" {
				continue
			}
			seen[l] = true
			todo = append(todo, needs[l]...)
			if k := strings.LastIndexByte(l, '_'); k >= 0 {
				todo = append(todo, l[:k])
			}
		}
		for _, l := range slices.Sorted(maps.Keys(seen)) {
			out[unit] = append(out[unit], byLocale[l]...)
		}
	}
	return out, nil
}
