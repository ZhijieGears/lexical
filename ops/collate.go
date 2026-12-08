package ops

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"

	"golang.org/x/text/language"

	"github.com/ZhijieGears/lexical/gen"
)

type SortOptions struct {
	Language string
	Numeric  bool
	Strength gen.SortRequestStrength
}

type tailoring struct {
	table    *ceTable
	settings collationSettings
	reorder  []reorderRange
}

type reorderRange struct {
	start, limit uint32
	offset       int64
}

type collator struct {
	c        *Collation
	table    *ceTable
	settings collationSettings
	reorder  []reorderRange

	secs  []uint16
	cases []byte
	ters  []uint16
}

func (c *Collation) Sort(o SortOptions, values []string) (gen.SortResult, error) {
	k, err := c.collator(o)
	if err != nil {
		return gen.SortResult{}, err
	}
	return gen.SortResult{Order: k.sort(values)}, nil
}

func (k *collator) sort(values []string) []int {
	c := k.c
	var buf []byte
	ends := make([]int, len(values))
	var cps []rune
	var ces []uint64
	for i, v := range values {
		cps = nfdRunes(v, cps[:0])
		ces = c.appendCEs(ces[:0], k.table, cps, k.settings.numeric)
		buf = k.key(ces, buf)
		ends[i] = len(buf)
	}
	keys := make([][]byte, len(values))
	start := 0
	for i, end := range ends {
		keys[i] = buf[start:end:end]
		start = end
	}
	order := make([]int, len(values))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return bytes.Compare(keys[a], keys[b]) })
	return order
}

func (c *Collation) collator(o SortOptions) (*collator, error) {
	tag, _ := language.Parse(o.Language)
	locale, typ := c.resolve(tag)
	t, err := c.tailoring(locale, typ)
	if err != nil {
		return nil, err
	}
	s, reorder := t.settings, t.reorder
	kw := uKeywords(tag)
	switch kw["ka"] {
	case "shifted":
		s.shifted = true
	case "noignore":
		s.shifted = false
	}
	if v, ok := kw["kb"]; ok {
		s.backwards = v == "true"
	}
	if v, ok := kw["kc"]; ok {
		s.caseLevel = v == "true"
	}
	if v := kw["kv"]; v != "" {
		if top, ok := c.maxVariableTop(v); ok {
			s.variableTop = top
		}
	}
	// A script order that names a code twice is not valid (UTS #35 part 5, section 3.13); it is ignored.
	if v := kw["kr"]; v != "" {
		if r, err := c.reorderRanges(strings.Split(v, "-")); err == nil {
			reorder = r
		}
	}
	switch kw["kf"] {
	case "upper":
		s.caseFirst = caseFirstUpper
	case "lower":
		s.caseFirst = caseFirstLower
	case "false":
		s.caseFirst = caseFirstOff
	}
	if v, ok := kw["kn"]; ok {
		s.numeric = v == "true"
	}
	if o.Numeric {
		s.numeric = true
	}
	switch o.Strength {
	case gen.SortRequestStrengthPrimary:
		s.strength = strPrimary
	case gen.SortRequestStrengthSecondary:
		s.strength = strSecondary
	case gen.SortRequestStrengthTertiary:
		s.strength = strTertiary
	}
	return &collator{c: c, table: t.table, settings: s, reorder: reorder}, nil
}

func (c *Collation) Check() error {
	for _, name := range slices.Sorted(maps.Keys(c.ruleKeys)) {
		l, typ := splitCollationKey(name)
		if _, err := c.tailoring(l, typ); err != nil {
			return err
		}
	}
	return nil
}

func (c *Collation) tailoring(locale, typ string) (*tailoring, error) {
	name := collationKeyName(locale, typ)
	c.mu.Lock()
	defer c.mu.Unlock()
	if t, ok := c.tailorings[name]; ok {
		return t, nil
	}
	rules, found := c.rulesText(name)
	if !found {
		return nil, fmt.Errorf("collation %s: no such rules", name)
	}
	t, err := c.build(rules)
	if err == nil {
		t.reorder, err = c.reorderRanges(t.settings.reorder)
	}
	if err != nil {
		return nil, fmt.Errorf("collation %s: %w", name, err)
	}
	c.tailorings[name] = t
	return t, nil
}

// uKeywords reads the -u- extension of a tag; a key without a value means "true" (BCP 47 extension U, RFC 6067).
func uKeywords(tag language.Tag) map[string]string {
	kw := map[string]string{}
	ext, ok := tag.Extension('u')
	if !ok {
		return kw
	}
	key := ""
	for _, tok := range strings.Split(ext.String(), "-")[1:] {
		if len(tok) == 2 {
			key = tok
			kw[key] = "true"
			continue
		}
		if key == "" {
			continue
		}
		if kw[key] == "true" {
			kw[key] = tok
		} else {
			kw[key] += "-" + tok
		}
	}
	return kw
}

// resolve finds the CLDR collation file and type for a language tag. A script other than the language's likely one
// is part of the locale name; collations inherit by truncation except where CLDR lists a parent for them
// (UTS #35 part 1, section 4.1.3).
func (c *Collation) resolve(tag language.Tag) (string, string) {
	base, script, region := tag.Raw()
	lang := base.String()
	if lang == "und" {
		lang = "root"
	}
	likely := func(l string) string {
		s, _ := language.Make(l).Script()
		return s.String()
	}
	parts := []string{lang}
	sc := script.String()
	if sc == "Zzzz" && !c.isParent(lang+"_"+region.String()) {
		s, _ := tag.Script()
		sc = s.String()
	}
	if lang != "root" && sc != "Zzzz" && sc != likely(lang) {
		parts = append(parts, sc)
	}
	if r := region.String(); r != "ZZ" {
		parts = append(parts, r)
	}
	kw := uKeywords(tag)
	variant := kw["va"]
	if vs := tag.Variants(); len(vs) > 0 {
		variant = vs[0].String()
	}
	// equivalent mutant: CONDITIONALS_BOUNDARY, INVERT_LOGICAL: CLDR has no collation locale of a language and a variant
	if variant != "" && len(parts) > 1 {
		parts = append(parts, strings.ToUpper(variant))
	}
	var chain []string
	for name := strings.Join(parts, "_"); ; {
		if p, ok := c.parents[name]; ok {
			name = p
			continue
		}
		if _, ok := c.defaults[name]; ok || c.hasLocale(name) {
			chain = append(chain, name)
		}
		if name == "root" {
			break
		}
		// equivalent mutant: CONDITIONALS_BOUNDARY: k is never 0, a language subtag is never empty
		if k := strings.LastIndexByte(name, '_'); k >= 0 {
			name = name[:k]
		} else {
			name = "root"
		}
	}
	find := func(typ string) (string, bool) {
		for _, l := range chain {
			if c.ruleKeys[collationKeyName(l, typ)] {
				return l, true
			}
		}
		return "", false
	}
	// equivalent mutant: INVERT_LOGICAL: no rules have the empty type, so co "" finds none
	if co := kw["co"]; co != "" && !strings.HasPrefix(co, "private") {
		if l, ok := find(ldmlCollationType(co)); ok {
			return l, ldmlCollationType(co)
		}
	}
	typ := "standard"
	for _, l := range chain {
		if d, ok := c.defaults[l]; ok {
			typ = d
			break
		}
	}
	if l, ok := find(typ); ok {
		return l, typ
	}
	l, _ := find("standard")
	return l, "standard"
}

// A locale that CLDR 48.0 names as a collation parent (supplementalData.xml) is a locale of its own: ICU 78.3 sorts
// sr-ME by the Cyrillic sr rules, not by its likely script Latn.
func (c *Collation) isParent(name string) bool {
	for _, p := range c.parents {
		if p == name {
			return true
		}
	}
	return false
}

func (c *Collation) hasLocale(name string) bool { return c.locales[name] }

var specialGroups = []string{"space", "punct", "symbol", "currency", "digit"}

func (c *Collation) maxVariableTop(name string) (uint32, bool) {
	if !slices.Contains(specialGroups[:4], name) {
		return 0, false
	}
	for i, g := range c.groups {
		if slices.Contains(g.Codes, name) {
			return c.groups[i+1].Start - 1, true // equivalent mutant: ARITHMETIC_BASE: no character's primary lies next to a group's start
		}
	}
	return 0, false
}

// reorderRanges follows ICU 78.1 CollationData::makeReorderRanges (collationdata.cpp): special groups not named stay
// first, then the named groups in order, then the others in their order; groups named after "others" go last.
func (c *Collation) reorderRanges(codes []string) ([]reorderRange, error) {
	if len(codes) == 0 || (len(codes) == 1 && isOthers(codes[0])) {
		return nil, nil
	}
	groups := c.groups[:len(c.groups)-1]
	index := func(code string) int {
		for i, g := range groups {
			for _, x := range g.Codes {
				if strings.EqualFold(x, code) {
					return i
				}
			}
		}
		return -1
	}
	used := make([]bool, len(groups))
	var low, high []int
	named := map[string]bool{}
	for _, code := range codes {
		named[strings.ToLower(code)] = true
	}
	for _, s := range specialGroups {
		if i := index(s); i >= 0 && !named[s] {
			low = append(low, i)
			used[i] = true
		}
	}
	for k := 0; k < len(codes); k++ {
		if isOthers(codes[k]) {
			for _, code := range codes[k+1:] {
				if isOthers(code) {
					return nil, fmt.Errorf("reorder code others twice")
				}
				i := index(code)
				if i < 0 {
					continue
				}
				if used[i] {
					return nil, fmt.Errorf("reorder code %s twice", code)
				}
				used[i] = true
				high = append(high, i)
			}
			break
		}
		i := index(codes[k])
		if i < 0 {
			continue
		}
		if used[i] {
			return nil, fmt.Errorf("reorder code %s twice", codes[k])
		}
		used[i] = true
		low = append(low, i)
	}
	for i := range groups {
		if !used[i] {
			low = append(low, i)
		}
	}
	order := append(low, high...)
	next := int64(groups[0].Start)
	var ranges []reorderRange
	for _, i := range order {
		start, limit := groups[i].Start, c.groups[i+1].Start
		ranges = append(ranges, reorderRange{start: start, limit: limit, offset: next - int64(start)})
		next += int64(limit - start)
	}
	sort.Slice(ranges, func(a, b int) bool { return ranges[a].start < ranges[b].start }) // equivalent mutant: CONDITIONALS_BOUNDARY: starts differ
	return ranges, nil
}

func isOthers(code string) bool {
	return strings.EqualFold(code, "others") || strings.EqualFold(code, "Zzzz")
}

func (k *collator) reorderPrimary(p uint32) uint32 {
	r := k.reorder
	// equivalent mutant: CONDITIONALS_BOUNDARY: a group's first primary is only its U+FDD1 marker's, not a character's
	if len(r) == 0 || p < r[0].start || p >= r[len(r)-1].limit {
		return p
	}
	// equivalent mutant: CONDITIONALS_BOUNDARY: a group's first primary is only its U+FDD1 marker's, not a character's
	i := sort.Search(len(r), func(i int) bool { return r[i].limit > p })
	return uint32(int64(p) + r[i].offset) //nolint:gosec // a group moves to where another group was
}

// key writes a sort key: the primary weights (four bytes each), then for each further level a 0 separator and its
// weights. The levels follow ICU 78.1 CollationKeys::writeSortKeyUpToQuaternary (collationkeys.cpp) without its
// compression of common weights, which keeps the order.
func (k *collator) key(ces []uint64, dst []byte) []byte {
	s := &k.settings
	secs, cases, ters := k.secs[:0], k.cases[:0], k.ters[:0]
	defer func() { k.secs, k.cases, k.ters = secs, cases, ters }()
	var segStart int
	// equivalent mutant: CONDITIONALS_BOUNDARY: the variable top, one below a group's start, is no character's primary
	variable := func(p uint32) bool { return s.shifted && p != 0 && p <= s.variableTop && p > mergeSeparatorP }
	for i := 0; i < len(ces); i++ {
		ce := ces[i]
		p := uint32(ce >> 32)
		if variable(p) {
			for i+1 < len(ces) && uint32(ces[i+1]>>32) == 0 {
				i++
			}
			continue
		}
		if p != 0 {
			p = k.reorderPrimary(p)
			dst = binary.BigEndian.AppendUint32(dst, p)
		}
		lower32 := uint32(ce & 0xffffffff)
		if lower32 == 0 {
			continue
		}
		if s.strength >= strSecondary {
			sec := lower32 >> 16
			if s.backwards && p != 0 && p <= mergeSeparatorP {
				slices.Reverse(secs[segStart:])
				segStart = len(secs) + 1
				secs = append(secs, 0)
			} else if sec != 0 {
				secs = append(secs, uint16(sec))
			}
		}
		if s.caseLevel {
			skip := lower32 <= 0xffff // equivalent mutant: CONDITIONALS_BOUNDARY: no tertiary weight is 0xFFFF
			if s.strength == strPrimary {
				skip = p == 0
			}
			if !skip {
				c := lower32 >> 14 & 3
				if s.caseFirst == caseFirstUpper {
					cases = append(cases, byte(3-c))
				} else {
					cases = append(cases, byte(1+c))
				}
			}
		}
		if s.strength >= strTertiary {
			mask := uint32(onlyTertiaryMask)
			if s.caseFirst != caseFirstOff && !s.caseLevel {
				mask = caseAndTertiaryMask
			}
			t := lower32 & mask
			if t == 0 {
				continue
			}
			if s.caseFirst == caseFirstUpper && !s.caseLevel {
				switch {
				case t == commonWeight16:
					t = 0x8500
				case lower32 > 0xffff: // equivalent mutant: CONDITIONALS_BOUNDARY: no lower 32 bits are 0xFFFF
					t ^= 0xc000
					if t < 0xc500 { // equivalent mutant: CONDITIONALS_BOUNDARY: 0xC500 comes only from the common weight, taken above
						t -= 0x4000
					}
				default:
					t += 0x4000
				}
			}
			ters = append(ters, uint16(t))
		}
	}
	if s.backwards {
		slices.Reverse(secs[segStart:])
	}
	if s.strength >= strSecondary {
		dst = append(dst, 0)
		for _, w := range secs {
			dst = binary.BigEndian.AppendUint16(dst, w)
		}
	}
	if s.caseLevel {
		dst = append(dst, 0)
		dst = append(dst, cases...)
	}
	if s.strength >= strTertiary {
		dst = append(dst, 0)
		for _, w := range ters {
			dst = binary.BigEndian.AppendUint16(dst, w)
		}
	}
	return dst
}
