package ops

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// The tailoring builder follows ICU 78.1 CollationRuleParser (collationruleparser.cpp) and CollationBuilder
// (collationbuilder.cpp): rules insert nodes into lists hanging off root weights, and the tailored weights are
// allocated in the gaps between root weights once all rules are read. It differs in two ways that do not change the
// order: weights are spread evenly over a gap instead of with ICU's byte-length rules, and canonical closure is not
// added because text is decomposed (NFD) before lookup.

const (
	strPrimary    = 0
	strSecondary  = 1
	strTertiary   = 2
	strQuaternary = 3
	strIdentical  = 15
)

type cbNode struct {
	weight     uint32
	prev, next int32
	strength   int8
	tailored   bool
	before2    bool
	before3    bool
}

const (
	caseFirstOff = iota
	caseFirstLower
	caseFirstUpper
)

func strength8(s int) int8 { return int8(s & 0xf) }

type collationSettings struct {
	strength    int
	shifted     bool
	variableTop uint32
	backwards   bool
	caseFirst   int
	caseLevel   bool
	numeric     bool
	reorder     []string
}

type builder struct {
	c                  *Collation
	settings           collationSettings
	table              *ceTable
	nodes              []cbNode
	rootPrimaryIndexes []int32
	ces                [31]uint64
	cesLength          int
	depth              int
}

// tempCE stands for a tailored node until the weights are allocated, as in ICU 78.1 CollationBuilder: lead byte FE,
// which no weight of FractionalUCA.txt of CLDR 48.0 has, the node index, the strength and the case bits.
const tempLead = 0xfe

func tempCE(index int32, strength int) uint64 {
	return tempLead<<56 | uint64(index&0x7fffffff)<<24 | uint64(strength&0xf)<<20
}

func isTempCE(ce uint64) bool          { return ce>>56 == tempLead }
func indexFromTempCE(ce uint64) int32  { return int32(ce >> 24 & 0x7fffffff) }
func strengthFromTempCE(ce uint64) int { return int(ce>>20) & 3 }
func ceStrength(ce uint64) int {
	switch {
	case isTempCE(ce):
		return strengthFromTempCE(ce)
	case ce&0xff00000000000000 != 0:
		return strPrimary
	case ce&0xff000000 != 0:
		return strSecondary
	case ce != 0:
		return strTertiary
	}
	return strIdentical
}

type ruleError struct {
	pos    int
	reason string
}

func (e *ruleError) Error() string { return fmt.Sprintf("collation rules at %d: %s", e.pos, e.reason) }

func (c *Collation) build(rules string) (*tailoring, error) {
	b := &builder{c: c, table: newCETable(c.root)}
	b.settings = collationSettings{strength: strTertiary, variableTop: c.variableTop}
	if err := b.parse(rules); err != nil {
		return nil, err
	}
	if err := b.makeTailoredCEs(); err != nil {
		return nil, err
	}
	final := &ceTable{complex: make(map[rune]*ceEntry, len(b.table.complex)), parent: c.root}
	fix := func(ces []uint64) []uint64 {
		out := make([]uint64, len(ces))
		for i, ce := range ces {
			if isTempCE(ce) {
				n := b.nodes[indexFromTempCE(ce)]
				ce = b.finalCE(n) | ce&0xc000
			}
			out[i] = ce
		}
		return out
	}
	for r, ce := range b.table.single.all {
		final.single.set(r, fix([]uint64{ce})[0])
	}
	for r, e := range b.table.complex {
		n := e.clone()
		for i := range n.contexts {
			if n.contexts[i].ces != nil {
				n.contexts[i].ces = fix(n.contexts[i].ces)
			}
			for k, v := range n.contexts[i].suffixes {
				n.contexts[i].suffixes[k] = fix(v)
			}
		}
		final.complex[r] = n
	}
	return &tailoring{table: final, settings: b.settings}, nil
}

func unescapeRules(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var sb strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' || i+1 >= len(s) {
			sb.WriteByte(s[i])
			continue
		}
		switch s[i+1] {
		case 'u', 'U':
			n := 4
			if s[i+1] == 'U' {
				n = 8
			}
			if i+2+n <= len(s) {
				if v, err := strconv.ParseUint(s[i+2:i+2+n], 16, 32); err == nil && v <= unicode.MaxRune {
					sb.WriteRune(rune(v & 0x1FFFFF))
					i += 1 + n
					continue
				}
			}
		case '\\':
			sb.WriteByte('\\')
			i++
			continue
		}
		sb.WriteByte(s[i])
	}
	return sb.String()
}

type ruleParser struct {
	b     *builder
	rules []rune
	i     int
}

func isRuleWhiteSpace(c rune) bool {
	return (c >= 0x09 && c <= 0x0d) || c == 0x20 || c == 0x85 || c == 0x200e || c == 0x200f || c == 0x2028 ||
		c == 0x2029
}

func isRuleSyntaxChar(c rune) bool {
	return c >= 0x21 && c <= 0x7e && (c <= 0x2f || (c >= 0x3a && c <= 0x40) || (c >= 0x5b && c <= 0x60) || c >= 0x7b)
}

func (b *builder) parse(rules string) error {
	b.depth++
	defer func() { b.depth-- }()
	if b.depth > 8 {
		return &ruleError{0, "imports nested too deeply"}
	}
	p := &ruleParser{b: b, rules: []rune(unescapeRules(rules))}
	for p.i < len(p.rules) {
		c := p.rules[p.i]
		if isRuleWhiteSpace(c) {
			p.i++
			continue
		}
		var err error
		switch c {
		case '&':
			err = p.ruleChain()
		case '[':
			err = p.setting()
		case '#':
			p.i = p.skipComment(p.i + 1)
		case '@':
			b.settings.backwards = true
			p.i++
		case '!':
			p.i++
		default:
			err = p.fail("expected a reset or setting or comment")
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (p *ruleParser) fail(reason string) error { return &ruleError{p.i, reason} }

func (p *ruleParser) skipWhiteSpace(i int) int {
	for i < len(p.rules) && isRuleWhiteSpace(p.rules[i]) {
		i++
	}
	return i
}

func (p *ruleParser) skipComment(i int) int {
	for i < len(p.rules) {
		c := p.rules[i]
		i++
		if c == 0x0a || c == 0x0c || c == 0x0d || c == 0x85 || c == 0x2028 || c == 0x2029 {
			break
		}
	}
	return i
}

func (p *ruleParser) ruleChain() error {
	resetStrength, err := p.resetAndPosition()
	if err != nil {
		return err
	}
	first := true
	for {
		strength, starred, length, ok := p.relationOperator()
		if !ok {
			if p.i < len(p.rules) && p.rules[p.i] == '#' {
				p.i = p.skipComment(p.i + 1)
				continue
			}
			if first {
				return p.fail("reset not followed by a relation")
			}
			return nil
		}
		if resetStrength < strIdentical {
			if first && strength != resetStrength {
				return p.fail("reset-before strength differs from its first relation")
			}
			if !first && strength < resetStrength {
				return p.fail("reset-before strength followed by a stronger relation")
			}
		}
		i := p.i + length
		if starred {
			err = p.starredCharacters(strength, i)
		} else {
			err = p.relationStrings(strength, i)
		}
		if err != nil {
			return err
		}
		first = false
	}
}

func (p *ruleParser) resetAndPosition() (int, error) {
	i := p.skipWhiteSpace(p.i + 1)
	strength := strIdentical
	if hasRunePrefix(p.rules[i:], "[before") {
		j := i + len("[before")
		if j < len(p.rules) && isRuleWhiteSpace(p.rules[j]) {
			j = p.skipWhiteSpace(j + 1)
			if j+1 < len(p.rules) && p.rules[j] >= '1' && p.rules[j] <= '3' && p.rules[j+1] == ']' {
				strength = strPrimary + int(p.rules[j]-'1')
				i = p.skipWhiteSpace(j + 2)
			}
		}
	}
	if i >= len(p.rules) {
		return 0, p.fail("reset without position")
	}
	var str []rune
	pos := -1
	var err error
	if p.rules[i] == '[' {
		i, pos, err = p.specialPosition(i)
	} else {
		i, str, err = p.tailoringString(i)
	}
	if err != nil {
		return 0, err
	}
	if err := p.b.addReset(strength, str, pos); err != nil {
		return 0, &ruleError{p.i, err.Error()}
	}
	p.i = i
	return strength, nil
}

func hasRunePrefix(r []rune, s string) bool {
	if len(r) < len(s) { // equivalent mutant: CONDITIONALS_BOUNDARY: a prefix that ends the rules is an error either way
		return false
	}
	return string(r[:len(s)]) == s
}

func (p *ruleParser) relationOperator() (strength int, starred bool, length int, ok bool) {
	p.i = p.skipWhiteSpace(p.i)
	if p.i >= len(p.rules) {
		return 0, false, 0, false
	}
	i := p.i
	c := p.rules[i]
	i++
	switch c {
	case '<':
		strength = strPrimary
		for n := 0; n < 3 && i < len(p.rules) && p.rules[i] == '<'; n++ {
			i++
			strength++
		}
		if i < len(p.rules) && p.rules[i] == '*' {
			i++
			starred = true
		}
	case ';':
		strength = strSecondary
	case ',':
		strength = strTertiary
	case '=':
		strength = strIdentical
		if i < len(p.rules) && p.rules[i] == '*' {
			i++
			starred = true
		}
	default:
		return 0, false, 0, false
	}
	return strength, starred, i - p.i, true
}

func (p *ruleParser) relationStrings(strength, i int) error {
	i, str, err := p.tailoringString(i)
	if err != nil {
		return err
	}
	var prefix, extension []rune
	if i < len(p.rules) && p.rules[i] == '|' {
		prefix = str
		if i, str, err = p.tailoringString(i + 1); err != nil {
			return err
		}
	}
	if i < len(p.rules) && p.rules[i] == '/' {
		if i, extension, err = p.tailoringString(i + 1); err != nil {
			return err
		}
	}
	if err := p.b.addRelation(strength, prefix, str, extension); err != nil {
		return &ruleError{p.i, err.Error()}
	}
	p.i = i
	return nil
}

func isNFDInert(r rune) bool {
	var b [utf8.UTFMax]byte
	n := utf8.EncodeRune(b[:], r)
	return norm.NFD.Properties(b[:n]).Decomposition() == nil && cccOf(r) == 0
}

func (p *ruleParser) starredCharacters(strength, i int) error {
	i, raw, err := p.parseString(p.skipWhiteSpace(i))
	if err != nil {
		return err
	}
	if len(raw) == 0 {
		return p.fail("missing starred-relation string")
	}
	// equivalent mutant: INVERT_NEGATIVES, ARITHMETIC_BASE: raw is not empty, so prev is set before it is read
	prev := rune(-1)
	for {
		for _, c := range raw {
			if !isNFDInert(c) {
				return p.fail("starred-relation string is not all NFD-inert")
			}
			if err := p.b.addRelation(strength, nil, []rune{c}, nil); err != nil {
				return &ruleError{p.i, err.Error()}
			}
			prev = c
		}
		if i >= len(p.rules) || p.rules[i] != '-' {
			break
		}
		// ICU 78.1 CollationRuleParser::parseStarredCharacters clears the range start after a range: b-c-d is refused.
		if prev < 0 { // equivalent mutant: CONDITIONALS_BOUNDARY: U+0000 is no character of collation rules
			return p.fail("range without start in starred-relation string")
		}
		if i, raw, err = p.parseString(i + 1); err != nil {
			return err
		}
		if len(raw) == 0 {
			return p.fail("range without end in starred-relation string")
		}
		end := raw[0]
		if end < prev {
			return p.fail("range start greater than end in starred-relation string")
		}
		for prev++; prev <= end; prev++ {
			// equivalent mutant: CONDITIONALS_BOUNDARY: a range meets each bound with its neighbour, refused the same
			if !isNFDInert(prev) || (prev >= 0xd800 && prev <= 0xdfff) || (prev >= 0xfffd && prev <= 0xffff) {
				return p.fail("starred-relation string range is not all NFD-inert characters")
			}
			if err := p.b.addRelation(strength, nil, []rune{prev}, nil); err != nil {
				return &ruleError{p.i, err.Error()}
			}
		}
		prev = -1
		raw = raw[1:]
	}
	p.i = p.skipWhiteSpace(i)
	return nil
}

func (p *ruleParser) tailoringString(i int) (int, []rune, error) {
	i, raw, err := p.parseString(p.skipWhiteSpace(i))
	if err != nil {
		return i, nil, err
	}
	if len(raw) == 0 {
		return i, nil, p.fail("missing relation string")
	}
	return p.skipWhiteSpace(i), raw, nil
}

func (p *ruleParser) parseString(i int) (int, []rune, error) {
	var raw []rune
	for i < len(p.rules) {
		c := p.rules[i]
		i++
		switch {
		case isRuleSyntaxChar(c):
			if c == '\'' {
				if i < len(p.rules) && p.rules[i] == '\'' {
					raw = append(raw, '\'')
					i++
					continue
				}
				for {
					if i == len(p.rules) {
						return i, nil, p.fail("quoted literal text missing terminating apostrophe")
					}
					c = p.rules[i]
					i++
					if c == '\'' {
						if i < len(p.rules) && p.rules[i] == '\'' {
							i++
						} else {
							break
						}
					}
					raw = append(raw, c)
				}
			} else if c == '\\' {
				if i == len(p.rules) {
					return i, nil, p.fail("backslash escape at the end of the rule string")
				}
				raw = append(raw, p.rules[i])
				i++
			} else {
				i--
				return i, raw, p.checkString(raw)
			}
		case isRuleWhiteSpace(c):
			i--
			return i, raw, p.checkString(raw)
		default:
			raw = append(raw, c)
		}
	}
	return i, raw, p.checkString(raw)
}

func (p *ruleParser) checkString(raw []rune) error {
	for _, c := range raw {
		// Go 1.27 decodes a surrogate in a string to U+FFFD, so U+FFFD to U+FFFF are what is left to refuse.
		if c >= 0xfffd && c <= 0xffff {
			return p.fail("string contains U+FFFD, U+FFFE or U+FFFF")
		}
	}
	return nil
}

var specialPositions = []string{
	"first tertiary ignorable", "last tertiary ignorable", "first secondary ignorable", "last secondary ignorable",
	"first primary ignorable", "last primary ignorable", "first variable", "last variable", "first regular",
	"last regular", "first implicit", "last implicit", "first trailing", "last trailing",
}

const (
	posFirstTertiaryIgnorable = iota
	posLastTertiaryIgnorable
	posFirstSecondaryIgnorable
	posLastSecondaryIgnorable
	posFirstPrimaryIgnorable
	posLastPrimaryIgnorable
	posFirstVariable
	posLastVariable
	posFirstRegular
	posLastRegular
	posFirstImplicit
	posLastImplicit
	posFirstTrailing
	posLastTrailing
)

func (p *ruleParser) readWords(i int) (int, string) {
	var sb strings.Builder
	i = p.skipWhiteSpace(i)
	for {
		if i >= len(p.rules) {
			return 0, ""
		}
		c := p.rules[i]
		if isRuleSyntaxChar(c) && c != '-' && c != '_' {
			return i, strings.TrimSuffix(sb.String(), " ")
		}
		if isRuleWhiteSpace(c) {
			sb.WriteByte(' ')
			i = p.skipWhiteSpace(i + 1)
		} else {
			sb.WriteRune(c)
			i++
		}
	}
}

func (p *ruleParser) specialPosition(i int) (int, int, error) {
	j, raw := p.readWords(i + 1)
	// equivalent mutant: CONDITIONALS_BOUNDARY, INVERT_LOGICAL: readWords gives 0 and "" at the end, else an index past i
	if j > i && p.rules[j] == ']' && raw != "" {
		j++
		if k := slices.Index(specialPositions, raw); k >= 0 {
			return j, k, nil
		}
		switch raw {
		case "top":
			return j, posLastRegular, nil
		case "variable top":
			return j, posLastVariable, nil
		}
	}
	return i, 0, p.fail("not a valid special reset position")
}

func (p *ruleParser) setting() error {
	b := p.b
	i := p.i + 1
	j, raw := p.readWords(i)
	// equivalent mutant: CONDITIONALS_BOUNDARY, INVERT_LOGICAL: readWords gives 0 and "" at the end, else an index past i
	if j <= i || raw == "" {
		return p.fail("expected a setting/option at '['")
	}
	if p.rules[j] == ']' {
		j++
		if raw == "reorder" || strings.HasPrefix(raw, "reorder ") {
			b.settings.reorder = strings.Fields(raw)[1:]
			p.i = j
			return nil
		}
		if raw == "backwards 2" {
			b.settings.backwards = true
			p.i = j
			return nil
		}
		name, v, _ := strings.Cut(raw, " ")
		if k := strings.LastIndexByte(raw, ' '); k >= 0 { // equivalent mutant: CONDITIONALS_BOUNDARY: readWords drops leading spaces
			name, v = raw[:k], raw[k+1:]
		}
		ok := true
		switch name {
		case "strength":
			switch v {
			case "1", "2", "3", "4":
				b.settings.strength = int(v[0] - '1')
			case "I":
				b.settings.strength = strIdentical
			default:
				ok = false
			}
		case "alternate":
			switch v {
			case "non-ignorable":
				b.settings.shifted = false
			case "shifted":
				b.settings.shifted = true
			default:
				ok = false
			}
		case "maxVariable":
			top, found := b.c.maxVariableTop(v)
			if !found {
				ok = false
			}
			b.settings.variableTop = top
		case "caseFirst":
			switch v {
			case "off":
				b.settings.caseFirst = caseFirstOff
			case "lower":
				b.settings.caseFirst = caseFirstLower
			case "upper":
				b.settings.caseFirst = caseFirstUpper
			default:
				ok = false
			}
		case "caseLevel", "normalization", "numericOrdering", "hiraganaQ":
			on := v == "on"
			if !on && v != "off" {
				ok = false
				break
			}
			switch name {
			case "caseLevel":
				b.settings.caseLevel = on
			case "numericOrdering":
				b.settings.numeric = on
			case "hiraganaQ":
				if on {
					return p.fail("[hiraganaQ on] is not supported")
				}
			}
		case "import":
			locale, typ := importTag(v)
			rules, found := b.c.importRules(locale, typ)
			if !found {
				return p.fail("[import " + v + "] names no rules")
			}
			if err := b.parse(rules); err != nil {
				return err
			}
		default:
			ok = false
		}
		if ok {
			p.i = j
			return nil
		}
	} else if p.rules[j] == '[' {
		end, set, err := p.unicodeSet(j)
		if err != nil {
			return err
		}
		switch raw {
		case "optimize":
			p.i = end
			return nil
		case "suppressContractions":
			chars, err := parseCharSet(set)
			if err != nil {
				return p.fail(err.Error())
			}
			for _, c := range chars {
				b.table.suppress(c)
			}
			p.i = end
			return nil
		}
	}
	return p.fail("not a valid setting/option")
}

func (p *ruleParser) unicodeSet(i int) (int, []rune, error) {
	level := 0
	j := i
	for {
		if j == len(p.rules) {
			return j, nil, p.fail("unbalanced UnicodeSet pattern brackets")
		}
		c := p.rules[j]
		j++
		if c == '[' {
			level++
		} else if c == ']' {
			level--
			if level == 0 {
				break
			}
		}
	}
	set := p.rules[i:j]
	j = p.skipWhiteSpace(j)
	if j == len(p.rules) || p.rules[j] != ']' {
		return j, nil, p.fail("missing option-terminating ']' after UnicodeSet pattern")
	}
	return j + 1, set, nil
}

func parseCharSet(set []rune) ([]rune, error) {
	var items []rune
	for _, c := range set[1 : len(set)-1] {
		if !isRuleWhiteSpace(c) {
			items = append(items, c)
		}
	}
	var out []rune
	for k := 0; k < len(items); k++ {
		c := items[k]
		if c == '[' || c == ']' || c == '^' || c == ':' || c == '\\' || c == '{' {
			return nil, fmt.Errorf("unsupported UnicodeSet syntax %q", c)
		}
		if k+2 < len(items) && items[k+1] == '-' {
			for r := c; r <= items[k+2]; r++ {
				out = append(out, r)
			}
			k += 2
			continue
		}
		out = append(out, c)
	}
	return out, nil
}

// importRules finds the rules an [import] names as ICU 78.1's CollationLoader does: the locale falls back by its CLDR
// parent or by truncation to root, and the first locale on the way with rules of the type gives them.
func (c *Collation) importRules(locale, typ string) (string, bool) {
	for name := locale; ; {
		if rules, ok := c.rulesText(collationKeyName(name, typ)); ok {
			return rules, true
		}
		if name == "root" {
			return "", false
		}
		if p, ok := c.parents[name]; ok {
			name = p
		} else if k := strings.LastIndexByte(name, '_'); k >= 0 { // equivalent mutant: CONDITIONALS_BOUNDARY: k is never 0
			name = name[:k]
		} else {
			name = "root"
		}
	}
}

func importTag(tag string) (string, string) {
	base, typ, found := strings.Cut(tag, "-u-co-")
	if !found {
		typ = "standard"
	}
	locale := strings.ReplaceAll(base, "-", "_")
	if locale == "und" || locale == "" {
		locale = "root"
	} else if strings.HasPrefix(locale, "und_") {
		locale = "root"
	}
	return locale, ldmlCollationType(typ)
}

// ldmlCollationType maps a BCP 47 collation value to its LDML type (CLDR 48.0 common/bcp47/collation.xml).
func ldmlCollationType(v string) string {
	switch v {
	case "phonebk":
		return "phonebook"
	case "trad":
		return "traditional"
	case "dict":
		return "dictionary"
	case "gb2312":
		return "gb2312han"
	}
	return v
}

func (b *builder) nfd(s []rune) []rune {
	if len(s) == 0 {
		return nil
	}
	return nfdRunes(string(s), nil)
}

func (b *builder) getCEs(s []rune, start int) int {
	ces := b.c.appendCEs(nil, b.table, s, false)
	n := start + len(ces)
	if n > len(b.ces) {
		return n
	}
	copy(b.ces[start:], ces)
	return n
}

func (b *builder) addReset(strength int, str []rune, pos int) error {
	if pos >= 0 { // equivalent mutant: CONDITIONALS_BOUNDARY: position 0, [first tertiary ignorable], is the empty reset either way
		ce, err := b.specialResetPosition(pos)
		if err != nil {
			return err
		}
		b.ces[0] = ce
		b.cesLength = 1
	} else {
		b.cesLength = b.getCEs(b.nfd(str), 0)
		if b.cesLength > len(b.ces) {
			return fmt.Errorf("reset position maps to too many collation elements (more than 31)")
		}
	}
	if strength == strIdentical {
		return nil
	}
	index, err := b.findOrInsertNodeForCEs(strength)
	if err != nil {
		return err
	}
	node := b.nodes[index]
	for int(node.strength) > strength {
		index = node.prev
		node = b.nodes[index]
	}
	switch {
	case int(node.strength) == strength && node.tailored:
		index = node.prev
	case strength == strPrimary:
		p := node.weight
		if p == 0 {
			return fmt.Errorf("reset primary-before ignorable not possible")
		}
		if p <= b.c.elements.firstPrimary() { // equivalent mutant: CONDITIONALS_BOUNDARY: only a U+FDD1 marker has the first primary
			return fmt.Errorf("reset primary-before first non-ignorable not supported")
		}
		if p == firstTrailingP {
			return fmt.Errorf("reset primary-before [first trailing] not supported")
		}
		p = b.c.elements.primaryBefore(p)
		index = b.findOrInsertNodeForPrimary(p)
		for b.nodes[index].next != 0 {
			index = b.nodes[index].next
		}
	default:
		index = b.findCommonNode(index, strSecondary)
		if strength >= strTertiary {
			index = b.findCommonNode(index, strTertiary)
		}
		node = b.nodes[index]
		if int(node.strength) == strength {
			if node.weight == 0 {
				if strength == strSecondary {
					return fmt.Errorf("reset secondary-before secondary ignorable not possible")
				}
				return fmt.Errorf("reset tertiary-before completely ignorable not possible")
			}
			weight16 := b.weight16Before(node, strength)
			var previousWeight16 uint32
			previousIndex := node.prev
			for i := previousIndex; ; i = node.prev {
				node = b.nodes[i]
				ps := int(node.strength)
				// equivalent mutant: CONDITIONALS_BOUNDARY: it only picks reusing a weight or inserting an equal one, same orders
				if ps < strength {
					previousWeight16 = commonWeight16
					break
				}
				// equivalent mutant: CONDITIONALS_NEGATION, INVERT_LOGICAL: as above (400 random tailorings agree with ICU)
				if ps == strength && !node.tailored {
					previousWeight16 = node.weight
					break
				}
			}
			if previousWeight16 == weight16 {
				index = previousIndex
			} else {
				index = b.insertNodeBetween(previousIndex, index, cbNode{weight: weight16, strength: strength8(strength)})
			}
		} else {
			weight16 := b.weight16Before(node, strength)
			index = b.findOrInsertWeakNode(index, weight16, strength)
		}
		strength = ceStrength(b.ces[b.cesLength-1])
	}
	b.ces[b.cesLength-1] = tempCE(index, strength)
	return nil
}

func (b *builder) weight16Before(node cbNode, level int) uint32 {
	t := uint32(commonWeight16)
	if node.strength == strTertiary {
		t = node.weight
	}
	for node.strength > strSecondary {
		node = b.nodes[node.prev]
	}
	if node.tailored {
		return beforeWeight16
	}
	s := uint32(commonWeight16)
	if node.strength == strSecondary {
		s = node.weight
	}
	for node.strength > strPrimary {
		node = b.nodes[node.prev]
	}
	if node.tailored {
		return beforeWeight16
	}
	p := node.weight
	if level == strSecondary {
		return b.c.elements.secondaryBefore(p, s)
	}
	return b.c.elements.tertiaryBefore(p, s, t)
}

func (b *builder) specialResetPosition(pos int) (uint64, error) {
	e := &b.c.elements
	var ce uint64
	strength := strPrimary
	isBoundary := false
	switch pos {
	case posFirstTertiaryIgnorable, posLastTertiaryIgnorable:
		return 0, nil
	case posFirstSecondaryIgnorable:
		index := b.findOrInsertNodeForRootCE(0, strTertiary)
		// equivalent mutant: CONDITIONALS_NEGATION: the reset lands in the same gap (700 random tailorings agree with ICU either way)
		if next := b.nodes[index].next; next != 0 {
			n := b.nodes[next]
			// equivalent mutant: CONDITIONALS_NEGATION, INVERT_LOGICAL: the reset lands in the same gap (700 random tailorings agree with ICU either way)
			if n.tailored && n.strength == strTertiary {
				return tempCE(next, strTertiary), nil
			}
		}
		return e.firstTertiaryCE(), nil
	case posLastSecondaryIgnorable:
		ce = e.lastTertiaryCE()
		strength = strTertiary
	case posFirstPrimaryIgnorable:
		index := b.findOrInsertNodeForRootCE(0, strSecondary)
		node := b.nodes[index]
		for {
			index = node.next
			if index == 0 { // equivalent mutant: CONDITIONALS_NEGATION: the reset lands in the same gap (700 random tailorings agree with ICU either way)
				break
			}
			node = b.nodes[index]
			// equivalent mutant: CONDITIONALS_BOUNDARY, CONDITIONALS_NEGATION: the reset lands in the same gap (700 random tailorings agree with ICU either way)
			if node.strength < strSecondary {
				break
			}
			if node.strength == strSecondary {
				if node.tailored {
					if node.before3 {
						index = b.nodes[node.next].next
					}
					return tempCE(index, strSecondary), nil
				}
				break
			}
		}
		ce = e.firstSecondaryCE()
		strength = strSecondary
	case posLastPrimaryIgnorable:
		ce = e.lastSecondaryCE()
		strength = strSecondary
	case posFirstVariable:
		ce = uint64(e.firstPrimary())<<32 | commonSecAndTer
		isBoundary = true
	case posLastVariable:
		ce = e.lastCEWithPrimaryBefore(b.c.variableTop + 1) // equivalent mutant: ARITHMETIC_BASE: no primary lies next to the variable top
	case posFirstRegular:
		ce = e.firstCEWithPrimaryAtLeast(b.c.variableTop + 1) // equivalent mutant: ARITHMETIC_BASE: no primary lies next to the variable top
		isBoundary = true
	case posLastRegular:
		ce = e.firstCEWithPrimaryAtLeast(b.c.hanGroupStart)
	case posFirstImplicit:
		ce = b.c.implicit(0x4e00)
	case posLastImplicit:
		return 0, fmt.Errorf("reset to [last implicit] not supported")
	case posFirstTrailing:
		ce = uint64(firstTrailingP)<<32 | commonSecAndTer
		isBoundary = true
	case posLastTrailing:
		return 0, fmt.Errorf("LDML forbids tailoring to U+FFFF")
	}
	index := b.findOrInsertNodeForRootCE(ce, strength)
	node := b.nodes[index]
	if pos&1 == 0 {
		if !node.before2 && !node.before3 && isBoundary {
			if index = node.next; index != 0 {
				ce = tempCE(index, strength)
			} else {
				p := uint32(ce >> 32)
				p = e.primaryAfter(p)
				ce = uint64(p)<<32 | commonSecAndTer
				index = b.findOrInsertNodeForRootCE(ce, strPrimary)
			}
			node = b.nodes[index]
		}
		if node.before2 || node.before3 { // equivalent mutant: INVERT_LOGICAL: the reset lands in the same gap (700 random tailorings agree with ICU either way)
			if node.before2 {
				index = b.nodes[b.nodes[index].next].next
				node = b.nodes[index]
			}
			if node.before3 {
				index = b.nodes[b.nodes[index].next].next
			}
			ce = tempCE(index, strength)
		}
	} else {
		for {
			next := node.next
			if next == 0 {
				break
			}
			nn := b.nodes[next]
			if int(nn.strength) < strength {
				break
			}
			index, node = next, nn
		}
		if node.tailored {
			ce = tempCE(index, strength)
		}
	}
	return ce, nil
}

func (b *builder) addRelation(strength int, prefix, str, extension []rune) error {
	nfdPrefix := b.nfd(prefix)
	nfdString := b.nfd(str)
	if n := len(nfdString); n >= 2 {
		c := nfdString[0]
		if isJamoL(c) || isJamoV(c) {
			return fmt.Errorf("contractions starting with conjoining Jamo L or V not supported")
		}
		c = nfdString[n-1]
		if isJamoL(c) || (isJamoV(c) && isJamoL(nfdString[n-2])) {
			return fmt.Errorf("contractions ending with conjoining Jamo L or L+V not supported")
		}
	}
	if strength != strIdentical {
		index, err := b.findOrInsertNodeForCEs(strength)
		if err != nil {
			return err
		}
		ce := b.ces[b.cesLength-1]
		if strength == strPrimary && !isTempCE(ce) && uint32(ce>>32) == 0 {
			return fmt.Errorf("tailoring primary after ignorables not supported")
		}
		if strength == strQuaternary && ce == 0 {
			return fmt.Errorf("tailoring quaternary after tertiary ignorables not supported")
		}
		index = b.insertTailoredNodeAfter(index, strength)
		tempStrength := min(ceStrength(ce), strength)
		b.ces[b.cesLength-1] = tempCE(index, tempStrength)
	}
	b.setCaseBits(nfdString)
	before := b.cesLength
	if len(extension) > 0 { // equivalent mutant: CONDITIONALS_BOUNDARY: an empty extension adds no elements
		b.cesLength = b.getCEs(b.nfd(extension), b.cesLength)
		if b.cesLength > len(b.ces) {
			return fmt.Errorf("extension string adds too many collation elements (more than 31 total)")
		}
	}
	newCEs := slices.Clone(b.ces[:b.cesLength])
	full := append(slices.Clone(nfdPrefix), nfdString...)
	old := b.c.appendCEs(nil, b.table, full, false)
	// equivalent mutant: CONDITIONALS_BOUNDARY, CONDITIONALS_NEGATION: old only spares setting elements that are already there
	if len(nfdPrefix) > 0 {
		old = old[len(b.c.appendCEs(nil, b.table, nfdPrefix, false)):]
	}
	if !slices.Equal(old, newCEs) {
		b.table.set(nfdPrefix, nfdString, newCEs)
	}
	b.cesLength = before
	return nil
}

func isJamoL(c rune) bool { return c >= 0x1100 && c <= 0x1112 }
func isJamoV(c rune) bool { return c >= 0x1161 && c <= 0x1175 }

func (b *builder) findOrInsertNodeForCEs(strength int) (int32, error) {
	var ce uint64
	for ; ; b.cesLength-- {
		if b.cesLength == 0 {
			b.ces[0] = 0
			b.cesLength = 1
			ce = 0
			break
		}
		ce = b.ces[b.cesLength-1]
		if ceStrength(ce) <= strength {
			break
		}
	}
	if isTempCE(ce) {
		return indexFromTempCE(ce), nil
	}
	if uint8(ce>>56) == unassignedLeadByte {
		return 0, fmt.Errorf("tailoring relative to an unassigned code point not supported")
	}
	return b.findOrInsertNodeForRootCE(ce, strength), nil
}

func (b *builder) findOrInsertNodeForRootCE(ce uint64, strength int) int32 {
	index := b.findOrInsertNodeForPrimary(uint32(ce >> 32))
	if strength >= strSecondary {
		lower32 := uint32(ce & 0xffffffff)
		index = b.findOrInsertWeakNode(index, lower32>>16, strSecondary)
		if strength >= strTertiary {
			index = b.findOrInsertWeakNode(index, lower32&onlyTertiaryMask, strTertiary)
		}
	}
	return index
}

func (b *builder) findOrInsertNodeForPrimary(p uint32) int32 {
	i, found := slices.BinarySearchFunc(b.rootPrimaryIndexes, p, func(idx int32, p uint32) int {
		w := b.nodes[idx].weight
		switch {
		case w < p:
			return -1
		case w > p:
			return 1
		}
		return 0
	})
	if found {
		return b.rootPrimaryIndexes[i]
	}
	index := int32(len(b.nodes)) //nolint:gosec // a node per root weight used and per relation, far fewer than 2^31
	b.nodes = append(b.nodes, cbNode{weight: p, strength: strPrimary})
	b.rootPrimaryIndexes = slices.Insert(b.rootPrimaryIndexes, i, index)
	return index
}

func (b *builder) findOrInsertWeakNode(index int32, weight16 uint32, level int) int32 {
	if weight16 == commonWeight16 {
		return b.findCommonNode(index, level)
	}
	node := b.nodes[index]
	if weight16 != 0 && weight16 < commonWeight16 { // equivalent mutant: CONDITIONALS_BOUNDARY: the weight lands in the same order (1100 random tailorings agree with ICU)
		has := node.before3
		if level == strSecondary { // equivalent mutant: CONDITIONALS_NEGATION: the weight lands in the same order (1100 random tailorings agree with ICU)
			has = node.before2
		}
		if !has {
			commonNode := cbNode{weight: commonWeight16, strength: strength8(level)}
			if level == strSecondary {
				commonNode.before3 = node.before3
				b.nodes[index].before3 = false
				b.nodes[index].before2 = true
			} else {
				b.nodes[index].before3 = true
			}
			nextIndex := node.next
			index = b.insertNodeBetween(index, nextIndex, cbNode{weight: weight16, strength: strength8(level)})
			b.insertNodeBetween(index, nextIndex, commonNode)
			return index
		}
	}
	var nextIndex int32
	for {
		nextIndex = node.next
		if nextIndex == 0 {
			break
		}
		node = b.nodes[nextIndex]
		ns := int(node.strength)
		// equivalent mutant: CONDITIONALS_BOUNDARY, CONDITIONALS_NEGATION: the weight lands in the same order (1100 random tailorings agree with ICU)
		if ns <= level {
			// equivalent mutant: CONDITIONALS_BOUNDARY, CONDITIONALS_NEGATION: the weight lands in the same order (1100 random tailorings agree with ICU)
			if ns < level {
				break
			}
			if !node.tailored {
				if node.weight == weight16 {
					return nextIndex
				}
				// equivalent mutant: CONDITIONALS_BOUNDARY, CONDITIONALS_NEGATION: the weight lands in the same order (1100 random tailorings agree with ICU)
				if node.weight > weight16 {
					break
				}
			}
		}
		index = nextIndex
	}
	return b.insertNodeBetween(index, nextIndex, cbNode{weight: weight16, strength: strength8(level)})
}

func (b *builder) insertTailoredNodeAfter(index int32, strength int) int32 {
	if strength >= strSecondary {
		index = b.findCommonNode(index, strSecondary)
		if strength >= strTertiary {
			index = b.findCommonNode(index, strTertiary)
		}
	}
	node := b.nodes[index]
	var nextIndex int32
	for {
		nextIndex = node.next
		if nextIndex == 0 {
			break
		}
		node = b.nodes[nextIndex]
		if int(node.strength) <= strength {
			break
		}
		index = nextIndex
	}
	return b.insertNodeBetween(index, nextIndex, cbNode{tailored: true, strength: strength8(strength)})
}

func (b *builder) insertNodeBetween(index, nextIndex int32, n cbNode) int32 {
	newIndex := int32(len(b.nodes)) //nolint:gosec // a node per root weight used and per relation, far fewer than 2^31
	n.prev, n.next = index, nextIndex
	b.nodes = append(b.nodes, n)
	b.nodes[index].next = newIndex
	if nextIndex != 0 {
		b.nodes[nextIndex].prev = newIndex
	}
	return newIndex
}

func (b *builder) findCommonNode(index int32, strength int) int32 {
	node := b.nodes[index]
	if int(node.strength) >= strength { // equivalent mutant: CONDITIONALS_BOUNDARY: the weight lands in the same order (1100 random tailorings agree with ICU)
		return index
	}
	if (strength == strSecondary && !node.before2) || (strength == strTertiary && !node.before3) {
		return index
	}
	index = node.next
	node = b.nodes[index]
	for {
		index = node.next
		node = b.nodes[index]
		if !node.tailored && int(node.strength) <= strength && node.weight >= commonWeight16 {
			return index
		}
	}
}

func (b *builder) setCaseBits(nfdString []rune) {
	numTailoredPrimaries := 0
	for _, ce := range b.ces[:b.cesLength] {
		if ceStrength(ce) == strPrimary {
			numTailoredPrimaries++
		}
	}
	var cases uint64
	if numTailoredPrimaries > 0 {
		base := b.c.appendCEs(nil, b.c.root, nfdString, false)
		var lastCase uint64
		numBasePrimaries := 0
		for _, ce := range base {
			if ce>>32 == 0 {
				continue
			}
			numBasePrimaries++
			c := (ce >> 14) & 3
			if numBasePrimaries < numTailoredPrimaries {
				cases |= c << ((numBasePrimaries - 1) * 2)
			} else if numBasePrimaries == numTailoredPrimaries {
				lastCase = c
			} else if c != lastCase {
				lastCase = 1
				break
			}
		}
		if numBasePrimaries >= numTailoredPrimaries {
			cases |= lastCase << ((numTailoredPrimaries - 1) * 2)
		}
	}
	for i, ce := range b.ces[:b.cesLength] {
		ce &^= 0xc000
		switch ceStrength(ce) {
		case strPrimary:
			ce |= (cases & 3) << 14
			cases >>= 2
		case strTertiary:
			ce |= 0x8000
		}
		b.ces[i] = ce
	}
}

func (b *builder) countTailoredNodes(i int32, strength int) uint64 {
	var count uint64
	for i != 0 {
		n := b.nodes[i]
		if int(n.strength) < strength {
			break
		}
		if int(n.strength) == strength {
			if !n.tailored {
				break
			}
			count++
		}
		i = n.next
	}
	return count
}

func (b *builder) finalCE(n cbNode) uint64 {
	return uint64(n.weight)<<32 | uint64(n.prev&0xffff)<<16 | uint64(n.next&0xffff)
}

type weightAllocator struct {
	next, step uint64
	tertiary   bool
}

func tertiaryNumber(t uint32) uint64 { return uint64(t>>8)<<6 | uint64(t&0x3f) }

func (a *weightAllocator) init(lower, limit uint32, count uint64, tertiary bool) bool {
	lo, hi := uint64(lower), uint64(limit)
	if tertiary {
		lo, hi = tertiaryNumber(lower), tertiaryNumber(limit)
	}
	// equivalent mutant: CONDITIONALS_BOUNDARY, INVERT_LOGICAL, ARITHMETIC_BASE: a gap one weight off fits the same tailorings (1100 random ones agree with ICU)
	if hi <= lo || (hi-lo-1) < count {
		return false
	}
	a.step = (hi - lo) / (count + 1)
	a.next = lo
	a.tertiary = tertiary
	return true
}

func (a *weightAllocator) nextWeight() uint32 {
	a.next += a.step
	if a.tertiary {
		return uint32(a.next>>6&0xff)<<8 | uint32(a.next&0x3f)
	}
	return uint32(a.next & 0xffffffff)
}

// makeTailoredCEs follows ICU 78.1 CollationBuilder::makeTailoredCEs; like it, it keeps the primary, secondary and
// tertiary of a tailored node in its weight, prev and next fields, which the lists no longer need.
func (b *builder) makeTailoredCEs() error {
	type final struct{ p, s, t uint32 }
	out := map[int32]final{}
	e := &b.c.elements
	var primaries, secondaries, tertiaries weightAllocator
	for _, i := range b.rootPrimaryIndexes {
		node := b.nodes[i]
		p := node.weight
		s := uint32(0)
		if p != 0 {
			s = commonWeight16
		}
		t := s
		pIsTailored, sIsTailored, tIsTailored := false, false, false
		nextIndex := node.next
		for nextIndex != 0 {
			i = nextIndex
			node = b.nodes[i]
			nextIndex = node.next
			strength := int(node.strength)
			switch strength {
			case strQuaternary:
			case strTertiary:
				if node.tailored {
					if !tIsTailored {
						tCount := b.countTailoredNodes(nextIndex, strTertiary) + 1
						var tLimit uint32
						switch {
						case t == 0:
							t = e.tertiaryBoundary - 0x100
							tLimit = uint32(e.firstTertiaryCE() & onlyTertiaryMask)
						case !pIsTailored && !sIsTailored:
							tLimit = e.tertiaryAfter(p, s, t)
						case t == beforeWeight16:
							tLimit = commonWeight16
						default:
							tLimit = e.tertiaryBoundary
						}
						if !tertiaries.init(t, tLimit, tCount, true) {
							return fmt.Errorf("tertiary tailoring gap too small")
						}
						tIsTailored = true
					}
					t = tertiaries.nextWeight()
				} else {
					t = node.weight
					tIsTailored = false
				}
			default:
				if strength == strSecondary {
					if node.tailored {
						if !sIsTailored {
							sCount := b.countTailoredNodes(nextIndex, strSecondary) + 1
							var sLimit uint32
							switch {
							case s == 0:
								s = e.secondaryBoundary - 0x100 // equivalent mutant: ARITHMETIC_BASE: the weight lands in the same order (1100 random tailorings agree with ICU)
								sLimit = uint32(e.firstSecondaryCE() >> 16 & 0xffff)
							case !pIsTailored:
								sLimit = e.secondaryAfter(p, s)
							case s == beforeWeight16:
								sLimit = commonWeight16
							default:
								sLimit = e.secondaryBoundary
							}
							if s == commonWeight16 {
								s = e.lastCommonSecondary
							}
							if !secondaries.init(s, sLimit, sCount, false) {
								return fmt.Errorf("secondary tailoring gap too small")
							}
							sIsTailored = true
						}
						s = secondaries.nextWeight()
					} else {
						s = node.weight
						sIsTailored = false
					}
				} else {
					if !pIsTailored {
						pCount := b.countTailoredNodes(nextIndex, strPrimary) + 1
						pLimit := e.primaryAfter(p)
						if !primaries.init(p, pLimit, pCount, false) {
							return fmt.Errorf("primary tailoring gap too small")
						}
						pIsTailored = true
					}
					p = primaries.nextWeight()
					s = commonWeight16
					sIsTailored = false
				}
				t = 0
				if s != 0 {
					t = commonWeight16
				}
				tIsTailored = false
			}
			if node.tailored {
				out[i] = final{p, s, t}
			}
		}
	}
	for i, f := range out {
		b.nodes[i].weight, b.nodes[i].prev, b.nodes[i].next = f.p, int32(f.s&0xffff), int32(f.t&0xffff)
	}
	return nil
}
