package ops

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// MeCab segments Japanese as MeCab 0.996 does with a dictionary in its source form
// (https://github.com/taku910/mecab/tree/master/mecab/src): the path of least cost through the dictionary words
// and the unknown words char.def and unk.def make up (tokenizer.cpp, viterbi.cpp).
type MeCab struct {
	trie   *runeTrie
	tokens [][]mecabToken
	unk    [][]mecabToken
	tags   []string
	matrix []int16
	lsize  int
	chars  []charInfo
	space  charInfo
}

type mecabToken struct {
	lid, rid uint16
	cost     int16
	tag      uint16
}

// charInfo is the CharInfo of MeCab 0.996 char_property.h: a bit per category the character is in, the category of its
// unknown words, and how they are made.
type charInfo struct {
	types       uint32
	defaultType uint8
	length      uint8
	group       bool
	invoke      bool
}

func (c charInfo) kindOf(d charInfo) bool { return c.types&d.types != 0 }

var errMeCabData = errors.New("mecab data")

func mecabTag(features string) string {
	f := strings.SplitN(features, ",", 5)
	var parts []string
	for _, p := range f[:min(4, len(f))] {
		if p != "*" {
			parts = append(parts, p)
		}
	}
	return strings.Join(parts, "-")
}

func NewMeCab(rows func(each func(kind, key, value string) error) error) (*MeCab, error) {
	m := &MeCab{}
	tagIDs := map[string]uint16{}
	type category struct {
		id                    int
		invoke, group, length int
	}
	categories := map[string]category{}
	unk := map[string]string{}
	words := map[string]string{}
	chars := map[string]string{}
	matrix := map[int]string{}
	rsize := 0
	err := rows(func(kind, key, value string) error {
		switch kind {
		case "word":
			words[key] = value
		case "unk":
			unk[key] = value
		case "category":
			var c category
			if _, err := fmt.Sscanf(value, "%d %d %d %d", &c.id, &c.invoke, &c.group, &c.length); err != nil {
				return fmt.Errorf("%w: category %q: %q", errMeCabData, key, value)
			}
			categories[key] = c
		case "chars":
			chars[key] = value
		case "matrix-size":
			if _, err := fmt.Sscanf(value, "%d %d", &m.lsize, &rsize); err != nil {
				return fmt.Errorf("%w: matrix size %q", errMeCabData, value)
			}
		case "matrix":
			r, err := strconv.Atoi(key)
			if err != nil {
				return fmt.Errorf("%w: matrix row %q", errMeCabData, key)
			}
			matrix[r] = value
		case "license":
		default:
			return fmt.Errorf("%w: unknown row kind %q", errMeCabData, kind)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	parse := func(lines string) ([]mecabToken, error) {
		var out []mecabToken
		for l := range strings.SplitSeq(lines, "\n") {
			f := strings.SplitN(l, " ", 4)
			if len(f) != 4 {
				return nil, fmt.Errorf("%w: entry %q", errMeCabData, l)
			}
			var n [3]int64
			for i := range n {
				var err error
				if n[i], err = strconv.ParseInt(f[i], 10, 16); err != nil {
					return nil, fmt.Errorf("%w: entry %q", errMeCabData, l)
				}
			}
			if n[0] < 0 || n[1] < 0 || int(n[0]) >= rsize || int(n[1]) >= m.lsize {
				return nil, fmt.Errorf("%w: ids out of the matrix in %q", errMeCabData, l)
			}
			t := mecabTag(f[3])
			id, ok := tagIDs[t]
			if !ok {
				id = uint16(len(m.tags)) //nolint:gosec // a few hundred tags
				tagIDs[t] = id
				m.tags = append(m.tags, t)
			}
			out = append(out, mecabToken{lid: uint16(n[0]), rid: uint16(n[1]), cost: int16(n[2]), tag: id}) //nolint:gosec // in the matrix, checked above
		}
		return out, nil
	}
	if m.lsize <= 0 || rsize <= 0 || len(matrix) != rsize || len(words) == 0 {
		return nil, fmt.Errorf("%w: no matrix or no words", errMeCabData)
	}
	m.matrix = make([]int16, m.lsize*rsize)
	for r, line := range matrix {
		f := strings.Fields(line)
		if r < 0 || r >= rsize || len(f) != m.lsize {
			return nil, fmt.Errorf("%w: matrix row %d", errMeCabData, r)
		}
		for l, c := range f {
			v, err := strconv.ParseInt(c, 10, 16)
			if err != nil {
				return nil, fmt.Errorf("%w: matrix row %d: %q", errMeCabData, r, c)
			}
			m.matrix[l+m.lsize*r] = int16(v)
		}
	}
	surfaces := make([]string, 0, len(words))
	for k := range words {
		surfaces = append(surfaces, k)
	}
	slices.Sort(surfaces)
	keys := make([][]rune, len(surfaces))
	m.tokens = make([][]mecabToken, len(surfaces))
	for i, k := range surfaces {
		keys[i] = []rune(k)
		if m.tokens[i], err = parse(words[k]); err != nil {
			return nil, err
		}
	}
	m.trie = newRuneTrie(keys)
	// char.def as CharProperty::compile of MeCab 0.996 reads it: every code starts in DEFAULT, later ranges win, and a character
	// in several categories takes its unknown words from the first.
	if _, ok := categories["DEFAULT"]; !ok {
		return nil, fmt.Errorf("%w: no DEFAULT category", errMeCabData)
	}
	m.unk = make([][]mecabToken, len(categories))
	for name, c := range categories {
		if c.id < 0 || c.id >= len(categories) || c.id >= 32 {
			return nil, fmt.Errorf("%w: category %s", errMeCabData, name)
		}
		lines, ok := unk[name]
		if !ok {
			return nil, fmt.Errorf("%w: category %s has no unknown words", errMeCabData, name)
		}
		if m.unk[c.id], err = parse(lines); err != nil {
			return nil, err
		}
	}
	encode := func(names []string) (charInfo, error) {
		first, ok := categories[names[0]]
		if !ok {
			return charInfo{}, fmt.Errorf("%w: category %q", errMeCabData, names[0])
		}
		ci := charInfo{defaultType: uint8(first.id), length: uint8(first.length), group: first.group != 0, invoke: first.invoke != 0} //nolint:gosec // under 18 categories, lengths under 16
		for _, n := range names {
			c, ok := categories[n]
			if !ok {
				return charInfo{}, fmt.Errorf("%w: category %q", errMeCabData, n)
			}
			ci.types += 1 << c.id
		}
		return ci, nil
	}
	def, err := encode([]string{"DEFAULT"})
	if err != nil {
		return nil, err
	}
	m.chars = make([]charInfo, 0x10000)
	for i := range m.chars {
		m.chars[i] = def
	}
	order := make([]string, 0, len(chars))
	for k := range chars {
		order = append(order, k)
	}
	slices.Sort(order)
	for _, k := range order {
		f := strings.Fields(chars[k])
		if len(f) < 3 {
			return nil, fmt.Errorf("%w: chars %q", errMeCabData, chars[k])
		}
		lo, err1 := strconv.ParseUint(strings.TrimPrefix(f[0], "0x"), 16, 16)
		hi, err2 := strconv.ParseUint(strings.TrimPrefix(f[1], "0x"), 16, 16)
		if err1 != nil || err2 != nil || lo > hi {
			return nil, fmt.Errorf("%w: chars %q", errMeCabData, chars[k])
		}
		ci, err := encode(f[2:])
		if err != nil {
			return nil, err
		}
		for c := lo; c <= hi; c++ {
			m.chars[c] = ci
		}
	}
	m.space = m.chars[0x20]
	return m, nil
}

// info is getCharInfo of MeCab 0.996: characters outside UCS-2 read as code 0 (utf8_to_ucs2 in ucs.h), and so does the end of
// the text, where MeCab reads the terminating NUL.
func (m *MeCab) info(s []rune, i int) charInfo {
	if i >= len(s) || s[i] > 0xFFFF {
		return m.chars[0]
	}
	return m.chars[s[i]]
}

type mecabNode struct {
	start, end int
	lid, rid   uint16
	wcost      int16
	tag        uint16
	cost       int64
	prev       int32
	enext      int32
}

const maxGroupingSize = 24 // DEFAULT_MAX_GROUPING_SIZE of MeCab 0.996 common.h

// lookup is Tokenizer::lookup of MeCab 0.996: the nodes that start at pos, in the order of MeCab's list (the last made first).
func (m *MeCab) lookup(s []rune, pos int, nodes *[]mecabNode, out []int32) []int32 {
	out = out[:0]
	// seekToOtherType of MeCab 0.996 from pos over spaces, each character compared with the one before.
	begin2, c := pos, m.space
	var cinfo charInfo
	for begin2 < len(s) {
		cinfo = m.info(s, begin2)
		if !c.kindOf(cinfo) {
			break
		}
		c = cinfo
		begin2++
	}
	if begin2 == len(s) {
		return out
	}
	add := func(t mecabToken, end int) {
		*nodes = append(*nodes, mecabNode{start: begin2, end: end, lid: t.lid, rid: t.rid, wcost: t.cost, tag: t.tag, prev: -1, enext: -1})
		out = append(out, int32(len(*nodes)-1)) //nolint:gosec // nodes of one value
	}
	node := 0
	for i := begin2; i < len(s); i++ {
		if node = m.trie.child(node, s[i]); node < 0 {
			break
		}
		if v := m.trie.value[node]; v >= 0 {
			for _, t := range m.tokens[v] {
				add(t, i+1)
			}
		}
	}
	found := len(out) > 0
	if found && !cinfo.invoke {
		slices.Reverse(out)
		return out
	}
	addUnknown := func(end int) {
		for _, t := range m.unk[cinfo.defaultType] {
			add(t, end)
		}
	}
	begin3 := begin2 + 1
	groupEnd := -1
	if cinfo.group {
		e, c, n := begin3, cinfo, 0
		for e < len(s) {
			f := m.info(s, e)
			if !c.kindOf(f) {
				break
			}
			c = f
			e++
			n++
		}
		if n <= maxGroupingSize {
			addUnknown(e)
		}
		groupEnd = e
	}
	for i := 1; i <= int(cinfo.length); i++ {
		if begin3 > len(s) {
			break
		}
		if begin3 == groupEnd {
			continue
		}
		addUnknown(begin3)
		if !cinfo.kindOf(m.info(s, begin3)) {
			break
		}
		begin3++
	}
	if len(out) == 0 {
		addUnknown(begin3)
	}
	slices.Reverse(out)
	return out
}

// Cut is Viterbi::viterbi of MeCab 0.996: spaces between words are not words.
func (m *MeCab) Cut(text string, tags bool) []Word {
	s := []rune(text)
	n := len(s)
	nodes := make([]mecabNode, 1, 4*n+2)
	nodes[0] = mecabNode{prev: -1, enext: -1}
	endHead := make([]int32, n+1)
	for i := range endHead {
		endHead[i] = -1
	}
	endHead[0] = 0
	connect := func(pos int, r int32) {
		best, bestNode := int64(0), int32(-1)
		rn := &nodes[r]
		for l := endHead[pos]; l >= 0; l = nodes[l].enext {
			c := nodes[l].cost + int64(m.matrix[int(nodes[l].rid)+m.lsize*int(rn.lid)]) + int64(rn.wcost)
			if bestNode < 0 || c < best {
				best, bestNode = c, l
			}
		}
		rn.cost, rn.prev = best, bestNode
	}
	var begins []int32
	for pos := range n {
		if endHead[pos] < 0 {
			continue
		}
		begins = m.lookup(s, pos, &nodes, begins)
		for _, r := range begins {
			connect(pos, r)
			e := nodes[r].end
			nodes[r].enext = endHead[e]
			endHead[e] = r
		}
	}
	nodes = append(nodes, mecabNode{prev: -1, enext: -1})
	eos := int32(len(nodes) - 1) //nolint:gosec // nodes of one value
	for pos := n; pos >= 0; pos-- {
		if endHead[pos] >= 0 {
			connect(pos, eos)
			break
		}
	}
	var path []int32
	for i := nodes[eos].prev; i > 0; i = nodes[i].prev {
		path = append(path, i)
	}
	out := make([]Word, len(path))
	for k, i := range path {
		w := Word{Text: string(s[nodes[i].start:nodes[i].end])}
		if tags {
			w.Tag = m.tags[nodes[i].tag]
		}
		out[len(path)-1-k] = w
	}
	return out
}
