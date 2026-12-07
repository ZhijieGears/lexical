package ops

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// Collation elements use the layout of ICU 78.1 (collation.h): the primary weight in the upper 32 bits, the secondary
// in bits 16..31 and the tertiary in bits 0..15, whose top two bits are the case bits (0 lowercase, 1 mixed, 2
// uppercase). Weights are the byte strings of FractionalUCA.txt of CLDR 48.0, left-aligned.
const (
	commonWeight16      = 0x0500
	beforeWeight16      = 0x0100
	commonSecAndTer     = 0x05000500
	onlyTertiaryMask    = 0x3f3f
	caseAndTertiaryMask = 0xff3f
	mergeSeparatorP     = 0x02000000 // U+FFFE in FractionalUCA.txt of CLDR 48.0
	unassignedLeadByte  = 0xe4       // FractionalUCA.txt of CLDR 48.0: FDD1 FDD0, "unassigned first primary"
	firstTrailingP      = 0xef020200
)

type CollationMapping struct {
	Prefix, Text string
	CEs          []uint64
}

// CollationGroup is a reordering group: its reorder codes are script codes or the special groups of ICU 78.1
// UColReorderCode (ucol.h): space, punct, symbol, currency and digit.
type CollationGroup struct {
	Start uint32
	Codes []string
}

type CollationData struct {
	Mappings []CollationMapping
	// Han lists the ranges of unified ideographs in their order, radical-stroke in FractionalUCA.txt of CLDR 48.0.
	Han    [][2]rune
	Digits map[rune]uint8
	Groups []CollationGroup
	// Unmapped are the collation elements of the U+FDD0 lines of FractionalUCA.txt of CLDR 48.0, which ICU 78.1 does
	// not map: weights that occur only inside expansions, and reserved boundaries.
	Unmapped [][]uint64
	// NumericPrimary leads numbers when digits sort by value: FDD0 0034 in FractionalUCA.txt of CLDR 48.0.
	NumericPrimary uint32
	// The three boundaries below are the weights that FractionalUCA.txt of CLDR 48.0 lists as fixed bytes.
	LastCommonSecondary, SecondaryBoundary, TertiaryBoundary uint32
	// Parents are the collation parents that are not the truncation (supplementalData.xml of CLDR 48.0).
	Defaults, Parents map[string]string
	// RuleKeys name every rule set, "<locale>/<type>"; ReadRules gives a set's rules when a language is first used, so
	// that loading reads none of them (launchpad docs/platform/gears.md section 3.3: a whole table is searched in
	// place).
	RuleKeys  []string
	ReadRules func(key string) (string, bool)
}

type ceContext struct {
	prefix   []rune
	ces      []uint64
	suffixes map[string][]uint64
	longest  int
}

type ceEntry struct {
	contexts []ceContext
}

type ceTable struct {
	single  ceMap
	complex map[rune]*ceEntry
	parent  *ceTable
}

func newCETable(parent *ceTable) *ceTable {
	return &ceTable{complex: map[rune]*ceEntry{}, parent: parent}
}

// ceMap keeps the collation elements in pages of 256 code points, 8 B each: the tables map dense ranges (a
// script, the ideographs a tailoring orders), which fill whole pages.
type ceMap struct {
	pages []*[256]uint64
}

// noCE marks an empty slot: the highest primary in FractionalUCA.txt of CLDR 48.0 is EF FF (U+FFFF), so no element has
// FFFFFFFF.
const noCE = ^uint64(0)

func (m *ceMap) get(c rune) (uint64, bool) {
	i := int(c >> 8)
	if i >= len(m.pages) || m.pages[i] == nil {
		return 0, false
	}
	ce := m.pages[i][c&0xff]
	return ce, ce != noCE
}

func (m *ceMap) set(c rune, ce uint64) {
	i := int(c >> 8)
	if i >= len(m.pages) {
		// equivalent mutant: ARITHMETIC_BASE, INVERT_NEGATIVES: more pages are only more nil pages
		m.pages = append(m.pages, make([]*[256]uint64, i+1-len(m.pages))...)
	}
	if m.pages[i] == nil {
		p := new([256]uint64)
		for k := range p {
			p[k] = noCE
		}
		m.pages[i] = p
	}
	m.pages[i][c&0xff] = ce
}

func (m *ceMap) remove(c rune) {
	if _, ok := m.get(c); ok {
		m.pages[c>>8][c&0xff] = noCE
	}
}

func (m *ceMap) all(yield func(rune, uint64) bool) {
	for i, p := range m.pages {
		if p == nil {
			continue
		}
		for k, ce := range p {
			if ce != noCE && !yield(rune((i<<8|k)&0x1fffff), ce) {
				return
			}
		}
	}
}

func (t *ceTable) lookup(c rune) (uint64, *ceEntry, bool) {
	for ; t != nil; t = t.parent {
		if e, ok := t.complex[c]; ok {
			return 0, e, true
		}
		if ce, ok := t.single.get(c); ok {
			return ce, nil, true
		}
	}
	return 0, nil, false
}

func (t *ceTable) entry(c rune) *ceEntry {
	if e, ok := t.complex[c]; ok {
		return e
	}
	var e *ceEntry
	if ce, inherited, ok := t.lookup(c); !ok {
		e = &ceEntry{contexts: []ceContext{{ces: nil}}}
	} else if inherited == nil {
		e = &ceEntry{contexts: []ceContext{{ces: []uint64{ce}}}}
	} else {
		e = inherited.clone()
	}
	t.single.remove(c)
	t.complex[c] = e
	return e
}

func (e *ceEntry) clone() *ceEntry {
	n := &ceEntry{contexts: make([]ceContext, len(e.contexts))}
	for i, x := range e.contexts {
		x.prefix = slices.Clone(x.prefix)
		x.ces = slices.Clone(x.ces)
		if x.suffixes != nil {
			s := make(map[string][]uint64, len(x.suffixes))
			for k, v := range x.suffixes {
				s[k] = slices.Clone(v)
			}
			x.suffixes = s
		}
		n.contexts[i] = x
	}
	return n
}

func (e *ceEntry) context(prefix []rune) *ceContext {
	for i := range e.contexts {
		if slices.Equal(e.contexts[i].prefix, prefix) {
			return &e.contexts[i]
		}
	}
	e.contexts = append(e.contexts, ceContext{prefix: slices.Clone(prefix)})
	slices.SortStableFunc(e.contexts, func(a, b ceContext) int { return len(b.prefix) - len(a.prefix) })
	for i := range e.contexts {
		if slices.Equal(e.contexts[i].prefix, prefix) {
			return &e.contexts[i]
		}
	}
	panic("unreachable")
}

func (t *ceTable) set(prefix, text []rune, ces []uint64) {
	c := text[0]
	if len(prefix) == 0 && len(text) == 1 && len(ces) == 1 {
		if _, ok := t.complex[c]; !ok {
			// equivalent mutant: INVERT_LOGICAL: an entry of the same elements looks up as the single element does
			if _, inherited, found := t.lookup(c); !found || inherited == nil {
				t.single.set(c, ces[0])
				return
			}
		}
	}
	x := t.entry(c).context(prefix)
	if len(text) == 1 {
		x.ces = slices.Clone(ces)
		return
	}
	if x.suffixes == nil {
		x.suffixes = map[string][]uint64{}
	}
	x.suffixes[string(text[1:])] = slices.Clone(ces)
	x.longest = max(x.longest, len(text)-1) // equivalent mutant: ARITHMETIC_BASE: longest only bounds the suffix search
}

func (t *ceTable) suppress(c rune) {
	_, e, ok := t.lookup(c)
	if !ok || e == nil {
		return
	}
	base := e.contexts[len(e.contexts)-1].ces
	// equivalent mutant: CONDITIONALS_NEGATION: every starter CLDR's rules suppress maps to one element
	if len(base) == 1 {
		delete(t.complex, c)
		t.single.set(c, base[0])
		return
	}
	t.complex[c] = &ceEntry{contexts: []ceContext{{ces: slices.Clone(base)}}}
}

type hanRange struct {
	first, last rune
	index       int
}

type Collation struct {
	*collationRoot
	ruleKeys  map[string]bool
	readRules func(key string) (string, bool)
	defaults  map[string]string
	parents   map[string]string
	locales   map[string]bool

	mu         sync.Mutex
	rules      map[string]string
	tailorings map[string]*tailoring
}

type collationRoot struct {
	root           *ceTable
	han            []hanRange
	hanCount       int
	digits         map[rune]uint8
	elements       rootElements
	groups         []CollationGroup
	numericPrimary uint32
	hanGroupStart  uint32
	variableTop    uint32
}

func (c *Collation) rulesText(key string) (string, bool) {
	if r, ok := c.rules[key]; ok {
		return r, true
	}
	if !c.ruleKeys[key] {
		return "", false
	}
	r, ok := c.readRules(key)
	if ok {
		c.rules[key] = r
	}
	return r, ok
}

func NewCollation(d CollationData) (*Collation, error) {
	c := &Collation{
		collationRoot: &collationRoot{root: newCETable(nil), digits: d.Digits, groups: d.Groups, numericPrimary: d.NumericPrimary},
		ruleKeys:      map[string]bool{}, readRules: d.ReadRules, defaults: d.Defaults, parents: d.Parents,
		locales: map[string]bool{}, rules: map[string]string{}, tailorings: map[string]*tailoring{},
	}
	for _, k := range d.RuleKeys {
		c.ruleKeys[k] = true
		l, _ := splitCollationKey(k)
		c.locales[l] = true
	}
	for _, r := range d.Han {
		if r[1] < r[0] {
			return nil, fmt.Errorf("han range %X..%X", r[0], r[1])
		}
		c.han = append(c.han, hanRange{first: r[0], last: r[1], index: c.hanCount})
		c.hanCount += int(r[1]-r[0]) + 1
	}
	sort.Slice(c.han, func(i, j int) bool { return c.han[i].first < c.han[j].first }) // equivalent mutant: CONDITIONALS_BOUNDARY: firsts differ
	if len(c.groups) < 2 {
		return nil, fmt.Errorf("collation groups missing")
	}
	for i := 1; i < len(c.groups); i++ {
		if c.groups[i].Start <= c.groups[i-1].Start {
			return nil, fmt.Errorf("collation groups out of order")
		}
	}
	var all [][]uint64
	for _, m := range d.Mappings {
		text := []rune(m.Text)
		if len(text) == 0 || len(m.CEs) == 0 {
			return nil, fmt.Errorf("mapping %q has no text or no collation elements", m.Text)
		}
		c.root.set([]rune(m.Prefix), text, m.CEs)
		all = append(all, m.CEs)
	}
	all = append(all, d.Unmapped...)
	if codes := c.groups[len(c.groups)-1].Codes; len(codes) != 0 {
		return nil, fmt.Errorf("the last collation group must end the reorderable range")
	}
	first, last := c.hanPrimaries()
	c.elements = newRootElements(all, first, last, d)
	for _, g := range c.groups {
		if slices.Contains(g.Codes, "Hani") {
			c.hanGroupStart = g.Start
		}
		if slices.Contains(g.Codes, "symbol") {
			c.variableTop = g.Start - 1 // equivalent mutant: ARITHMETIC_BASE: no character's primary is within one of a group's start
		}
	}
	if c.hanGroupStart == 0 || c.variableTop == 0 {
		return nil, fmt.Errorf("collation groups lack Hani or symbol")
	}
	return c, nil
}

func (c *Collation) hanIndex(r rune) (int, bool) {
	i := sort.Search(len(c.han), func(i int) bool { return c.han[i].last >= r })
	if i < len(c.han) && c.han[i].first <= r {
		return c.han[i].index + int(r-c.han[i].first), true
	}
	return 0, false
}

// Han primaries are three-byte weights from E0 02 02 on, as FractionalUCA.txt of CLDR 48.0 gives them to the ideographs
// in order.
func hanPrimary(i int) uint32 {
	return uint32(0xe0+i/(254*254))<<24 | uint32(2+i/254%254)<<16 | uint32(2+i%254)<<8 //nolint:gosec // i counts the ideographs, fewer than 254^3
}

func (c *Collation) hanPrimaries() (first, last uint32) {
	return hanPrimary(0), hanPrimary(c.hanCount - 1) // equivalent mutant: ARITHMETIC_BASE: past the last ideograph no character has a primary
}

// unassignedPrimary follows ICU 78.1 Collation::unassignedPrimaryFromCodePoint (collation.cpp), with the lead byte of
// the unassigned range of FractionalUCA.txt of CLDR 48.0.
func unassignedPrimary(r rune) uint32 {
	n := uint32(r&0x1fffff) + 1 // equivalent mutant: ARITHMETIC_BASE: shifting every unassigned code point keeps their order
	p := 2 + n%18*14
	n /= 18
	p |= (2 + n%254) << 8
	n /= 254
	p |= (4 + n) << 16
	return p | unassignedLeadByte<<24
}

func (c *Collation) implicit(r rune) uint64 {
	if i, ok := c.hanIndex(r); ok {
		return uint64(hanPrimary(i))<<32 | commonSecAndTer
	}
	return uint64(unassignedPrimary(r))<<32 | commonSecAndTer
}

// HanPrimaryOf gives the primary weight of a unified ideograph, for the [U+XXXX] notation of FractionalUCA.txt of CLDR
// 48.0.
func (d CollationData) HanPrimaryOf(r rune) (uint32, bool) {
	i := 0
	for _, x := range d.Han {
		if x[0] <= r && r <= x[1] {
			return hanPrimary(i + int(r-x[0])), true
		}
		i += int(x[1]-x[0]) + 1
	}
	return 0, false
}

var cccOf = func(r rune) uint8 {
	var b [utf8.UTFMax]byte
	n := utf8.EncodeRune(b[:], r)
	return norm.NFD.Properties(b[:n]).CCC()
}

// appendCEs appends the collation elements of NFD text cps by the Unicode Collation Algorithm (UTS #10 section
// 7): longest contiguous match, then discontiguous matching over unblocked non-starters (S2.1), prefixes as CLDR
// defines them (UTS #35 part 5), implicit weights otherwise; with numeric on, a run of decimal digits gives the
// collation elements of its value (ICU 78 CollationIterator::appendNumericCEs).
func (c *Collation) appendCEs(dst []uint64, t *ceTable, cps []rune, numeric bool) []uint64 {
	for i := 0; i < len(cps); {
		r := cps[i]
		if numeric {
			if _, ok := c.digits[r]; ok {
				j := i
				var ds []uint8
				for j < len(cps) {
					d, ok := c.digits[cps[j]]
					if !ok {
						break
					}
					ds = append(ds, d)
					j++
				}
				dst = c.appendNumeric(dst, ds)
				i = j
				continue
			}
		}
		ce, e, ok := t.lookup(r)
		if !ok {
			dst = append(dst, c.implicit(r))
			i++
			continue
		}
		if e == nil {
			dst = append(dst, ce)
			i++
			continue
		}
		x := e.match(cps[:i])
		ces := x.ces
		if ces == nil {
			ces = e.contexts[len(e.contexts)-1].ces
		}
		next := i + 1
		if x.suffixes != nil {
			for n := min(x.longest, len(cps)-i-1); n >= 1; n-- {
				if v, ok := x.suffixes[string(cps[i+1:i+1+n])]; ok {
					ces, next = v, i+1+n
					break
				}
			}
			if next < len(cps) && cccOf(cps[next]) != 0 {
				suffix := cps[i+1 : next : next]
				var skipped []rune
				var lastSkipped uint8
				m := next
				for ; m < len(cps); m++ {
					cc := cccOf(cps[m])
					if cc == 0 {
						break
					}
					if len(skipped) == 0 || lastSkipped < cc {
						if v, ok := x.suffixes[string(append(suffix, cps[m]))]; ok {
							suffix = append(suffix, cps[m])
							ces = v
							continue
						}
					}
					skipped = append(skipped, cps[m])
					lastSkipped = cc
				}
				// equivalent mutant: CONDITIONALS_BOUNDARY: with no mark taken the rewrite keeps cps as it is
				if len(suffix) > next-i-1 {
					rest := append(skipped, cps[m:]...)
					cps = append(cps[:next:next], rest...)
				}
			}
		}
		if ces == nil {
			dst = append(dst, c.implicit(r))
		} else {
			dst = append(dst, ces...)
		}
		i = next
	}
	return dst
}

// match gives the context with the longest prefix that before ends with; the contexts run from the longest prefix to
// the empty one, which every entry has.
func (e *ceEntry) match(before []rune) *ceContext {
	for i := range e.contexts {
		p := e.contexts[i].prefix
		if len(p) <= len(before) && slices.Equal(before[len(before)-len(p):], p) {
			return &e.contexts[i]
		}
	}
	panic("a collation entry without its context of no prefix")
}

// appendNumeric follows ICU 78.1 CollationIterator::appendNumericCEs and appendNumericSegmentCEs
// (collationiterator.cpp).
func (c *Collation) appendNumeric(dst []uint64, ds []uint8) []uint64 {
	pos := 0
	for {
		for pos < len(ds)-1 && ds[pos] == 0 { // equivalent mutant: CONDITIONALS_BOUNDARY: no digits left read as the value 0 too
			pos++
		}
		n := min(len(ds)-pos, 254)
		dst = c.appendNumericSegment(dst, ds[pos:pos+n])
		pos += n
		if pos >= len(ds) {
			return dst
		}
	}
}

func (c *Collation) appendNumericSegment(dst []uint64, ds []uint8) []uint64 {
	np := c.numericPrimary
	ce := func(p uint32) uint64 { return uint64(p)<<32 | commonSecAndTer }
	if len(ds) <= 7 {
		var value uint32
		for _, d := range ds {
			value = value*10 + uint32(d)
		}
		first, count := uint32(2), uint32(74)
		if value < count {
			return append(dst, ce(np|(first+value)<<16))
		}
		value -= count
		first += count
		count = 40
		if value < count*254 {
			return append(dst, ce(np|(first+value/254)<<16|(2+value%254)<<8))
		}
		value -= count * 254
		first += count
		count = 16
		if value < count*254*254 {
			p := np | (2 + value%254)
			value /= 254
			p |= (2 + value%254) << 8
			value /= 254
			p |= uint32(first+value%254) << 16
			return append(dst, ce(p))
		}
	}
	length := len(ds)
	pairs := (length + 1) / 2
	p := np | uint32(132-4+pairs)<<16 //nolint:gosec // at most 254 digits, so pairs <= 127
	for ds[length-1] == 0 && ds[length-2] == 0 {
		length -= 2
	}
	var pair uint32
	pos := 0
	if length&1 == 1 {
		pair, pos = uint32(ds[0]), 1
	} else {
		pair, pos = uint32(ds[0])*10+uint32(ds[1]), 2
	}
	pair = 11 + 2*pair
	shift := 8
	for pos < length {
		if shift == 0 {
			p |= pair
			dst = append(dst, ce(p))
			p = np
			shift = 16
		} else {
			p |= pair << shift
			shift -= 8
		}
		pair = 11 + 2*(uint32(ds[pos])*10+uint32(ds[pos+1]))
		pos += 2
	}
	p |= (pair - 1) << shift
	return append(dst, ce(p))
}

func nfdRunes(s string, dst []rune) []rune {
	if norm.NFD.QuickSpanString(s) < len(s) {
		s = norm.NFD.String(s)
	}
	for _, r := range s {
		dst = append(dst, r)
	}
	return dst
}

func collationKeyName(locale, typ string) string { return locale + "/" + typ }

func splitCollationKey(k string) (string, string) {
	l, t, _ := strings.Cut(k, "/")
	return l, t
}
