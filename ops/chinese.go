package ops

import (
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"
)

type span struct{ lo, hi int32 }

type Lexicon struct {
	keys   []string
	values []string
	first  map[rune]span
}

func NewLexicon(entries map[string]string) *Lexicon {
	l := &Lexicon{keys: make([]string, 0, len(entries)), first: map[rune]span{}}
	for k := range entries {
		if k != "" {
			l.keys = append(l.keys, k)
		}
	}
	slices.Sort(l.keys)
	l.keys = packStrings(l.keys)
	l.values = make([]string, len(l.keys))
	for i, k := range l.keys {
		l.values[i] = entries[k]
	}
	l.values = packStrings(l.values)
	for i, k := range l.keys {
		r, _ := utf8.DecodeRuneInString(k)
		s, ok := l.first[r]
		if !ok {
			s.lo = int32(i)
		}
		s.hi = int32(i + 1)
		l.first[r] = s
	}
	return l
}

func packStrings(ss []string) []string {
	n := 0
	for _, s := range ss {
		n += len(s)
	}
	var b strings.Builder
	b.Grow(n)
	for _, s := range ss {
		b.WriteString(s)
	}
	blob := b.String()
	out := make([]string, len(ss))
	at := 0
	for i, s := range ss {
		out[i] = blob[at : at+len(s)]
		at += len(s)
	}
	return out
}

func (l *Lexicon) Len() int { return len(l.keys) }

func (l *Lexicon) match(s string) (int, string, bool) {
	r, n := utf8.DecodeRuneInString(s)
	sp, ok := l.first[r]
	if !ok {
		return 0, "", false
	}
	lo, hi := int(sp.lo), int(sp.hi)
	best, bestN := -1, 0
	for {
		if l.keys[lo] == s[:n] {
			best, bestN = lo, n
		}
		if n == len(s) {
			break
		}
		_, m := utf8.DecodeRuneInString(s[n:])
		n += m
		p := s[:n]
		keys := l.keys[lo:hi]
		from := sort.Search(len(keys), func(i int) bool { return keys[i] >= p })
		keys = keys[from:]
		to := sort.Search(len(keys), func(i int) bool { return !strings.HasPrefix(keys[i], p) })
		if to == 0 {
			break
		}
		lo, hi = lo+from, lo+from+to
	}
	if best < 0 {
		return 0, "", false
	}
	return bestN, l.values[best], true
}

type matcher interface {
	match(s string) (int, string, bool)
}

type group struct {
	dicts []matcher
	union bool
}

func (g group) match(s string) (int, string, bool) {
	bestN, bestV, found := 0, "", false
	for _, d := range g.dicts {
		n, v, ok := d.match(s)
		if !ok {
			continue
		}
		if !g.union {
			return n, v, true
		}
		if !found || n > bestN {
			bestN, bestV, found = n, v, true
		}
	}
	return bestN, bestV, found
}

// The arity of the Ideographic Description Characters U+2FF0–U+2FFF, and the
// limits on an Ideographic Description Sequence, as OpenCC 1.4.2 src/UTF8Util.hpp
// treats them: a complete sequence is copied as one unit and never converted.
func idsArity(r rune) int {
	switch {
	case r == 0x2FF2 || r == 0x2FF3:
		return 3
	case r == 0x2FFE || r == 0x2FFF:
		return 1
	case r >= 0x2FF0 && r <= 0x2FFD:
		return 2
	}
	return 0
}

const (
	idsMaxDepth      = 16
	idsMaxCodePoints = 64
)

func idsConsume(s string, depth int, codePoints *int) (int, bool) {
	if s == "" || depth == 0 || *codePoints >= idsMaxCodePoints {
		return 0, false
	}
	r, n := utf8.DecodeRuneInString(s)
	*codePoints++
	arity := idsArity(r)
	for range arity {
		m, ok := idsConsume(s[n:], depth-1, codePoints)
		if !ok {
			return 0, false
		}
		n += m
	}
	return n, true
}

func unmatchedLen(s string) int {
	// equivalent mutant: CONDITIONALS_BOUNDARY: an arity-0 character consumes itself, as below
	if r, _ := utf8.DecodeRuneInString(s); idsArity(r) > 0 {
		codePoints := 0
		if n, ok := idsConsume(s, idsMaxDepth, &codePoints); ok {
			return n
		}
	}
	_, n := utf8.DecodeRuneInString(s)
	return n
}

func convertWith(m matcher, s string, out []byte) []byte {
	for i := 0; i < len(s); {
		if n, v, ok := m.match(s[i:]); ok {
			out = append(out, v...)
			i += n
			continue
		}
		n := unmatchedLen(s[i:])
		out = append(out, s[i:i+n]...)
		i += n
	}
	return out
}

type chain []matcher

func (c chain) convert(s string, out []byte) []byte {
	for _, m := range c[:len(c)-1] {
		s = string(convertWith(m, s, nil))
	}
	return convertWith(c[len(c)-1], s, out)
}

// ChineseConverter runs an OpenCC conversion: the normalization chain over the
// whole text, then the maximum-match segmentation, then the conversion chain over
// each segment (OpenCC 1.4.2 src/Config.cpp, SingleStageConverter.cpp).
type ChineseConverter struct {
	normalization chain
	segmentation  matcher
	conversion    chain
}

type configDict struct {
	Type          string       `json:"type"`
	File          string       `json:"file"`
	MatchPolicy   string       `json:"match_policy"`
	MayOutputTofu bool         `json:"may_output_tofu"`
	Dicts         []configDict `json:"dicts"`
}

type configStep struct {
	Dict configDict `json:"dict"`
}

type config struct {
	Normalization []configStep `json:"normalization"`
	Segmentation  *struct {
		Type string     `json:"type"`
		Dict configDict `json:"dict"`
	} `json:"segmentation"`
	ConversionChain []configStep `json:"conversion_chain"`
}

// Dictionaries marked may_output_tofu are left out of the conversion chain
// unless tofu is set and always kept in the segmentation (OpenCC 1.4.2
// src/Config.cpp, ParseDict and ParseSegmentation).
func NewChineseConverter(configJSON []byte, dicts map[string]*Lexicon, tofu bool) (*ChineseConverter, error) {
	var c config
	if err := json.Unmarshal(configJSON, &c); err != nil {
		return nil, err
	}
	var build func(d configDict, tofu bool) (matcher, error)
	build = func(d configDict, tofu bool) (matcher, error) {
		if d.MayOutputTofu && !tofu {
			return nil, nil
		}
		switch d.Type {
		case "ocd2", "text":
			name := strings.TrimSuffix(strings.TrimSuffix(d.File, ".ocd2"), ".txt")
			l, ok := dicts[name]
			if !ok {
				return nil, fmt.Errorf("no dictionary %s", name)
			}
			return l, nil
		case "group":
			if d.MatchPolicy != "" && d.MatchPolicy != "short_circuit" && d.MatchPolicy != "union" {
				return nil, fmt.Errorf("unknown match_policy %q", d.MatchPolicy)
			}
			g := group{union: d.MatchPolicy == "union"}
			for _, sub := range d.Dicts {
				m, err := build(sub, tofu)
				if err != nil {
					return nil, err
				}
				if m != nil {
					g.dicts = append(g.dicts, m)
				}
			}
			if len(g.dicts) == 0 {
				return nil, nil
			}
			return g, nil
		}
		return nil, fmt.Errorf("unknown dictionary type %q", d.Type)
	}
	steps := func(ss []configStep) (chain, error) {
		var out chain
		for _, s := range ss {
			m, err := build(s.Dict, tofu)
			if err != nil {
				return nil, err
			}
			if m != nil {
				out = append(out, m)
			}
		}
		return out, nil
	}
	cc := &ChineseConverter{}
	var err error
	if cc.normalization, err = steps(c.Normalization); err != nil {
		return nil, err
	}
	if cc.conversion, err = steps(c.ConversionChain); err != nil {
		return nil, err
	}
	if c.Segmentation != nil {
		if c.Segmentation.Type != "mmseg" {
			return nil, fmt.Errorf("unknown segmentation %q", c.Segmentation.Type)
		}
		if cc.segmentation, err = build(c.Segmentation.Dict, true); err != nil {
			return nil, err
		}
	}
	return cc, nil
}

func (c *ChineseConverter) Convert(s string) string {
	if len(c.normalization) > 0 {
		s = string(c.normalization.convert(s, nil))
	}
	if len(c.conversion) == 0 {
		return s
	}
	out := make([]byte, 0, len(s)+len(s)/5) // equivalent mutant: ARITHMETIC_BASE: only the capacity
	if c.segmentation == nil {
		return string(c.conversion.convert(s, out))
	}
	run := 0
	for i := 0; i < len(s); {
		if n, _, ok := c.segmentation.match(s[i:]); ok {
			if run < i { // equivalent mutant: CONDITIONALS_BOUNDARY: converting nothing adds nothing
				out = c.conversion.convert(s[run:i], out)
			}
			out = c.conversion.convert(s[i:i+n], out)
			i += n
			run = i
			continue
		}
		i += unmatchedLen(s[i:])
	}
	if run < len(s) { // equivalent mutant: CONDITIONALS_BOUNDARY: converting nothing adds nothing
		out = c.conversion.convert(s[run:], out)
	}
	return string(out)
}
