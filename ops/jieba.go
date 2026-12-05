package ops

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

type Word struct {
	Text string
	Tag  string
}

// Jieba segments Chinese as jieba 0.42.1 does (https://github.com/fxsjy/jieba/tree/v0.42.1): the most probable
// path through the dictionary words (jieba/__init__.py), with the hidden Markov models of jieba/finalseg and
// jieba/posseg for the runs of characters the dictionary does not cover.
type Jieba struct {
	runes    []rune
	first    []uint32
	count    []uint16
	freq     []uint32
	tag      []uint16
	tags     []string
	logTotal float64

	hmmStart [4]float64
	hmmTrans [4][4]float64
	hmmEmit  [4]map[rune]float64

	pos posModel
}

type posModel struct {
	names      []string
	rank       []int // jieba 0.42.1 posseg/viterbi.py compares states as Python tuples
	start      []float64
	trans      [][]posTrans
	transP     []float64
	emit       map[rune]charEmit
	charStates map[rune][]int
	all        []int // all_states of jieba 0.42.1 posseg/viterbi.py: the keys of prob_trans
	inTrans    []bool
}

type charEmit struct {
	states []int32
	p      []float64
}

func (c charEmit) of(y int) float64 {
	if i, ok := slices.BinarySearch(c.states, int32(y)); ok { //nolint:gosec // a few hundred states
		return c.p[i]
	}
	return minFloat
}

type posTrans struct {
	to int
	p  float64
}

// The B, M, E, S states of jieba 0.42.1 finalseg/__init__.py and their predecessors (PrevStatus).
const (
	hmmB, hmmM, hmmE, hmmS = 0, 1, 2, 3
	minFloat               = -3.14e100
)

var (
	hmmStates    = map[string]int{"B": hmmB, "M": hmmM, "E": hmmE, "S": hmmS}
	hmmRank      = [4]int{hmmB: 0, hmmE: 1, hmmM: 2, hmmS: 3}
	hmmPrevious  = [4][2]int{hmmB: {hmmE, hmmS}, hmmM: {hmmM, hmmB}, hmmS: {hmmS, hmmE}, hmmE: {hmmB, hmmM}}
	errJiebaData = errors.New("jieba data")
)

type dictWord struct {
	text string
	freq uint32
	tag  uint16
}

func NewJieba(rows func(each func(kind, key, value string) error) error) (*Jieba, error) {
	j := &Jieba{pos: posModel{charStates: map[rune][]int{}, emit: map[rune]charEmit{}}}
	for i := range j.hmmTrans {
		for k := range j.hmmTrans[i] {
			j.hmmTrans[i][k] = minFloat
		}
		j.hmmEmit[i] = map[rune]float64{}
	}
	tagIDs := map[string]uint16{"": 0}
	j.tags = []string{""}
	var words []dictWord
	var total uint64
	posID := func(name string) int {
		if i := slices.Index(j.pos.names, name); i >= 0 {
			return i
		}
		j.pos.names = append(j.pos.names, name)
		j.pos.start = append(j.pos.start, math.Inf(-1))
		j.pos.trans = append(j.pos.trans, nil)
		j.pos.inTrans = append(j.pos.inTrans, false)
		return len(j.pos.names) - 1
	}
	single := func(s string) (rune, error) {
		r := []rune(s)
		if len(r) != 1 {
			return 0, fmt.Errorf("%w: %q is not one character", errJiebaData, s)
		}
		return r[0], nil
	}
	hmm := func(s string) (int, error) {
		i, ok := hmmStates[s]
		if !ok {
			return 0, fmt.Errorf("%w: state %q", errJiebaData, s)
		}
		return i, nil
	}
	err := rows(func(kind, key, value string) error {
		var p float64
		if value != "" && kind != "word" && kind != "posseg-chars" {
			var err error
			if p, err = strconv.ParseFloat(value, 64); err != nil {
				return fmt.Errorf("%w: %s %q: %q", errJiebaData, kind, key, value)
			}
		}
		from, to, _ := strings.Cut(key, "|")
		switch kind {
		case "word":
			f, t, _ := strings.Cut(value, " ")
			n, err := strconv.ParseUint(f, 10, 32)
			if err != nil {
				return fmt.Errorf("%w: word %q: %q", errJiebaData, key, value)
			}
			id, ok := tagIDs[t]
			if !ok {
				id = uint16(len(j.tags)) //nolint:gosec // tens of tags
				tagIDs[t] = id
				j.tags = append(j.tags, t)
			}
			words = append(words, dictWord{text: key, freq: uint32(n), tag: id})
			total += n
		case "finalseg-start":
			s, err := hmm(key)
			if err != nil {
				return err
			}
			j.hmmStart[s] = p
		case "finalseg-trans":
			a, err := hmm(from)
			if err != nil {
				return err
			}
			b, err := hmm(to)
			if err != nil {
				return err
			}
			j.hmmTrans[a][b] = p
		case "finalseg-emit":
			s, err := hmm(from)
			if err != nil {
				return err
			}
			r, err := single(to)
			if err != nil {
				return err
			}
			j.hmmEmit[s][r] = p
		case "posseg-start":
			j.pos.start[posID(key)] = p
		case "posseg-trans":
			a := posID(from)
			j.pos.inTrans[a] = true
			if to != "" {
				j.pos.trans[a] = append(j.pos.trans[a], posTrans{to: posID(to), p: p})
			}
		case "posseg-emit":
			r, err := single(to)
			if err != nil {
				return err
			}
			c := j.pos.emit[r]
			c.states = append(c.states, int32(posID(from))) //nolint:gosec // a few hundred states
			c.p = append(c.p, p)
			j.pos.emit[r] = c
		case "posseg-chars":
			r, err := single(key)
			if err != nil {
				return err
			}
			for _, s := range strings.Fields(value) {
				if y := posID(s); !slices.Contains(j.pos.charStates[r], y) {
					j.pos.charStates[r] = append(j.pos.charStates[r], y)
				}
			}
		default:
			return fmt.Errorf("%w: unknown row kind %q", errJiebaData, kind)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(words) == 0 || total == 0 || len(j.pos.names) == 0 {
		return nil, fmt.Errorf("%w: no dictionary or no models", errJiebaData)
	}
	j.logTotal = math.Log(float64(total))
	j.buildTrie(words)
	j.pos.rank = make([]int, len(j.pos.names))
	order := make([]int, len(j.pos.names))
	for r, c := range j.pos.emit {
		idx := make([]int, len(c.states))
		for i := range idx {
			idx[i] = i
		}
		slices.SortFunc(idx, func(a, b int) int { return int(c.states[a] - c.states[b]) })
		sorted := charEmit{states: make([]int32, len(idx)), p: make([]float64, len(idx))}
		for i, k := range idx {
			sorted.states[i], sorted.p[i] = c.states[k], c.p[k]
		}
		j.pos.emit[r] = sorted
	}
	ns := len(j.pos.names)
	j.pos.transP = make([]float64, ns*ns)
	for i := range j.pos.transP {
		j.pos.transP[i] = math.Inf(-1)
	}
	for i := range order {
		order[i] = i
		if j.pos.inTrans[i] {
			j.pos.all = append(j.pos.all, i)
		}
		for _, tr := range j.pos.trans[i] {
			j.pos.transP[i*ns+tr.to] = tr.p
		}
	}
	slices.SortFunc(order, func(a, b int) int {
		pa, ta, _ := strings.Cut(j.pos.names[a], ",")
		pb, tb, _ := strings.Cut(j.pos.names[b], ",")
		if c := strings.Compare(pa, pb); c != 0 {
			return c
		}
		return strings.Compare(ta, tb)
	})
	for r, i := range order {
		j.pos.rank[i] = r
	}
	return j, nil
}

// A prefix of a word is a node with frequency 0, as gen_pfdict of jieba 0.42.1 adds them.
func (j *Jieba) buildTrie(words []dictWord) {
	slices.SortFunc(words, func(a, b dictWord) int { return strings.Compare(a.text, b.text) })
	words = slices.CompactFunc(words, func(a, b dictWord) bool { return a.text == b.text })
	rs := make([][]rune, len(words))
	for i, w := range words {
		rs[i] = []rune(w.text)
	}
	j.runes = append(j.runes, 0)
	j.first = append(j.first, 0)
	j.count = append(j.count, 0)
	j.freq = append(j.freq, 0)
	j.tag = append(j.tag, 0)
	type span struct{ node, lo, hi, depth int }
	queue := []span{{0, 0, len(words), 0}}
	for len(queue) > 0 {
		s := queue[0]
		queue = queue[1:]
		lo := s.lo
		if lo < s.hi && len(rs[lo]) == s.depth {
			j.freq[s.node] = words[lo].freq
			j.tag[s.node] = words[lo].tag
			lo++
		}
		j.first[s.node] = uint32(len(j.runes)) //nolint:gosec // under a million nodes
		for lo < s.hi {
			r := rs[lo][s.depth]
			hi := lo + 1
			for hi < s.hi && rs[hi][s.depth] == r {
				hi++
			}
			child := len(j.runes)
			j.runes = append(j.runes, r)
			j.first = append(j.first, 0)
			j.count = append(j.count, 0)
			j.freq = append(j.freq, 0)
			j.tag = append(j.tag, 0)
			j.count[s.node]++
			queue = append(queue, span{child, lo, hi, s.depth + 1})
			lo = hi
		}
	}
}

func (j *Jieba) child(node int, r rune) int {
	lo, hi := int(j.first[node]), int(j.first[node])+int(j.count[node])
	for lo < hi {
		m := (lo + hi) / 2
		switch {
		case j.runes[m] < r:
			lo = m + 1
		case j.runes[m] > r:
			hi = m
		default:
			return m
		}
	}
	return -1
}

func (j *Jieba) lookup(word []rune) (freq uint32, tag string) {
	node := 0
	for _, r := range word {
		if node = j.child(node, r); node < 0 {
			return 0, ""
		}
	}
	return j.freq[node], j.tags[j.tag[node]]
}

// Python's str.isspace, which re's \s follows for str patterns
// (https://docs.python.org/3/library/stdtypes.html#str.isspace): White_Space and the separators U+001C–U+001F.
func pySpace(r rune) bool { return unicode.IsSpace(r) || r >= 0x1c && r <= 0x1f }

func isHanRange(r rune) bool { return r >= 0x4e00 && r <= 0x9fd5 }

func isASCIIAlnum(r rune) bool { return r < 0x80 && (unicode.IsLetter(r) || unicode.IsDigit(r)) }

// re_han_default of jieba 0.42.1 __init__.py and re_han_internal of its posseg/__init__.py.
func hanDefault(r rune) bool {
	return isHanRange(r) || isASCIIAlnum(r) || strings.ContainsRune("+#&._%-", r)
}

func hanInternal(r rune) bool {
	return isHanRange(r) || isASCIIAlnum(r) || strings.ContainsRune("+#&._", r)
}

// Cut segments text as jieba.cut of jieba 0.42.1 (HMM on), or with tags as its posseg.cut.
func (j *Jieba) Cut(text string, tags bool) []Word {
	rs := []rune(text)
	var out []Word
	emit := func(w []rune, tag string) { out = append(out, Word{Text: string(w), Tag: tag}) }
	block := hanDefault
	if tags {
		block = hanInternal
	}
	for i := 0; i < len(rs); {
		k := i
		for k < len(rs) && block(rs[k]) {
			k++
		}
		if k > i {
			j.cutDAG(rs[i:k], tags, emit)
			i = k
			continue
		}
		for k < len(rs) && !block(rs[k]) {
			k++
		}
		for x := i; x < k; x++ {
			n := 1
			if rs[x] == '\r' && x+1 < k && rs[x+1] == '\n' {
				n = 2
			}
			emit(rs[x:x+n], "x")
			x += n - 1
		}
		i = k
	}
	if !tags {
		for i := range out {
			out[i].Tag = ""
		}
	}
	return out
}

func (j *Jieba) cutDAG(s []rune, tags bool, emit func([]rune, string)) {
	n := len(s)
	// get_DAG of jieba 0.42.1: the ends of the dictionary words that start at each position, with their frequencies.
	starts := make([]int, n+1)
	var ends []int
	var freqs []uint32
	for k := range n {
		starts[k] = len(ends)
		node := 0
		for i := k; i < n; i++ {
			if node = j.child(node, s[i]); node < 0 {
				break
			}
			if j.freq[node] > 0 {
				ends = append(ends, i)
				freqs = append(freqs, j.freq[node])
			}
		}
		if len(ends) == starts[k] {
			ends = append(ends, k)
			freqs = append(freqs, 0)
		}
	}
	starts[n] = len(ends)
	// calc of jieba 0.42.1: max over (log(freq or 1) - log(total) + route[x+1], x), ties to the larger x.
	score := make([]float64, n+1)
	next := make([]int, n+1)
	for idx := n - 1; idx >= 0; idx-- {
		best, bestX := math.Inf(-1), -1
		for e := starts[idx]; e < starts[idx+1]; e++ {
			f := max(freqs[e], 1)
			v := math.Log(float64(f)) - j.logTotal + score[ends[e]+1]
			if bestX < 0 || v > best || v == best && ends[e] > bestX {
				best, bestX = v, ends[e]
			}
		}
		score[idx], next[idx] = best, bestX
	}
	tagOf := func(w []rune) string {
		if !tags {
			return ""
		}
		if _, t := j.lookup(w); t != "" {
			return t
		}
		return "x"
	}
	var buf []rune
	flush := func() {
		switch {
		case len(buf) == 0:
		case len(buf) == 1:
			emit(buf, tagOf(buf))
		default:
			if f, _ := j.lookup(buf); f == 0 {
				if tags {
					j.posDetail(buf, emit)
				} else {
					j.hmmCut(buf, emit)
				}
			} else {
				for i := range buf {
					emit(buf[i:i+1], tagOf(buf[i:i+1]))
				}
			}
		}
		buf = nil
	}
	for x := 0; x < n; {
		y := next[x] + 1
		if y-x == 1 {
			buf = append(buf, s[x])
		} else {
			flush()
			emit(s[x:y], tagOf(s[x:y]))
		}
		x = y
	}
	flush()
}

// hmmCut is finalseg.cut of jieba 0.42.1: Chinese runs through the B, M, E, S model; the rest split at
// ([a-zA-Z0-9]+(?:\.\d+)?%?).
func (j *Jieba) hmmCut(s []rune, emit func([]rune, string)) {
	for i := 0; i < len(s); {
		k := i
		for k < len(s) && isHanRange(s[k]) {
			k++
		}
		if k > i {
			j.hmmViterbi(s[i:k], emit)
			i = k
			continue
		}
		for k < len(s) && !isHanRange(s[k]) {
			k++
		}
		splitPieces(s[i:k], finalsegSkip, func(p []rune) { emit(p, "") })
		i = k
	}
}

func isASCIIDigit(r rune) bool { return r >= '0' && r <= '9' }

func finalsegSkip(s []rune) int {
	n := 0
	for n < len(s) && isASCIIAlnum(s[n]) {
		n++
	}
	if n == 0 {
		return 0
	}
	if n+1 < len(s) && s[n] == '.' && isASCIIDigit(s[n+1]) {
		n += 2
		for n < len(s) && isASCIIDigit(s[n]) {
			n++
		}
	}
	if n < len(s) && s[n] == '%' {
		n++
	}
	return n
}

// re_skip_detail of jieba 0.42.1 posseg/__init__.py, ([\.0-9]+|[a-zA-Z0-9]+): the first alternative wins where it matches.
func possegSkip(s []rune) int {
	n := 0
	for n < len(s) && (s[n] == '.' || isASCIIDigit(s[n])) {
		n++
	}
	if n > 0 {
		return n
	}
	for n < len(s) && isASCIIAlnum(s[n]) {
		n++
	}
	return n
}

// re.split with a capturing pattern, without the empty pieces (https://docs.python.org/3/library/re.html#re.split).
func splitPieces(s []rune, match func([]rune) int, each func([]rune)) {
	from := 0
	for i := 0; i < len(s); {
		if n := match(s[i:]); n > 0 {
			if i > from {
				each(s[from:i])
			}
			each(s[i : i+n])
			i += n
			from = i
			continue
		}
		i++
	}
	if from < len(s) {
		each(s[from:])
	}
}

func (j *Jieba) hmmViterbi(obs []rune, emit func([]rune, string)) {
	n := len(obs)
	v := make([][4]float64, n)
	back := make([][4]int, n)
	em := func(y int, r rune) float64 {
		if p, ok := j.hmmEmit[y][r]; ok {
			return p
		}
		return minFloat
	}
	for y := range 4 {
		v[0][y] = j.hmmStart[y] + em(y, obs[0])
	}
	for t := 1; t < n; t++ {
		for y := range 4 {
			e := em(y, obs[t])
			best, bestY := 0.0, -1
			for _, y0 := range hmmPrevious[y] {
				p := v[t-1][y0] + j.hmmTrans[y0][y] + e
				if bestY < 0 || p > best || p == best && hmmRank[y0] > hmmRank[bestY] {
					best, bestY = p, y0
				}
			}
			v[t][y], back[t][y] = best, bestY
		}
	}
	state := hmmE
	if v[n-1][hmmS] >= v[n-1][hmmE] {
		state = hmmS
	}
	path := make([]int, n)
	for t := n - 1; t >= 0; t-- {
		path[t] = state
		state = back[t][state]
	}
	begin, nexti := 0, 0
	for i, p := range path {
		switch p {
		case hmmB:
			begin = i
		case hmmE:
			emit(obs[begin:i+1], "")
			nexti = i + 1
		case hmmS:
			emit(obs[i:i+1], "")
			nexti = i + 1
		}
	}
	if nexti < n {
		emit(obs[nexti:], "")
	}
}

// posDetail is __cut_detail of jieba 0.42.1 posseg/__init__.py: Chinese runs through the tagging model; numbers are m, Latin letters and
// digits eng, the rest x.
func (j *Jieba) posDetail(s []rune, emit func([]rune, string)) {
	for i := 0; i < len(s); {
		k := i
		for k < len(s) && isHanRange(s[k]) {
			k++
		}
		if k > i {
			j.posViterbi(s[i:k], emit)
			i = k
			continue
		}
		for k < len(s) && !isHanRange(s[k]) {
			k++
		}
		splitPieces(s[i:k], possegSkip, func(p []rune) {
			switch {
			case p[0] == '.' || isASCIIDigit(p[0]):
				emit(p, "m")
			case isASCIIAlnum(p[0]):
				emit(p, "eng")
			default:
				emit(p, "x")
			}
		})
		i = k
	}
}

// posViterbi is jieba 0.42.1 posseg/viterbi.py with __cut of posseg/__init__.py on its path. At each character only the states
// reachable from the previous ones are scored; ties go to the state Python's max picks, the larger tuple.
func (j *Jieba) posViterbi(obs []rune, emit func([]rune, string)) {
	m := &j.pos
	ns := len(m.names)
	n := len(obs)
	statesOf := func(r rune) []int {
		if s, ok := m.charStates[r]; ok {
			return s
		}
		return m.all
	}
	prevV, curV := make([]float64, ns), make([]float64, ns)
	back := make([]int32, n*ns)
	var prevStates, curStates, from []int
	e0 := m.emit[obs[0]]
	for _, y := range statesOf(obs[0]) {
		prevV[y] = m.start[y] + e0.of(y)
		prevStates = append(prevStates, y)
	}
	expect := make([]bool, ns)
	for t := 1; t < n; t++ {
		clear(expect)
		from = from[:0]
		anyExpect := false
		for _, y0 := range prevStates {
			if len(m.trans[y0]) > 0 {
				from = append(from, y0)
				for _, tr := range m.trans[y0] {
					expect[tr.to] = true
					anyExpect = true
				}
			}
		}
		curStates = curStates[:0]
		for _, y := range statesOf(obs[t]) {
			if expect[y] {
				curStates = append(curStates, y)
			}
		}
		if len(curStates) == 0 {
			if anyExpect {
				for y := range ns {
					if expect[y] {
						curStates = append(curStates, y)
					}
				}
			} else {
				curStates = append(curStates, m.all...)
			}
		}
		next := curStates[:0:0]
		et := m.emit[obs[t]]
		for _, y := range curStates {
			e := et.of(y)
			best, bestY := 0.0, -1
			for _, y0 := range from {
				p := prevV[y0] + m.transP[y0*ns+y] + e
				if bestY < 0 || p > best || p == best && m.rank[y0] > m.rank[bestY] {
					best, bestY = p, y0
				}
			}
			if bestY >= 0 {
				curV[y] = best
				back[t*ns+y] = int32(bestY)
				next = append(next, y)
			}
		}
		prevV, curV = curV, prevV
		prevStates, curStates = next, prevStates
	}
	state := -1
	for _, y := range prevStates {
		if state < 0 || prevV[y] > prevV[state] || prevV[y] == prevV[state] && m.rank[y] > m.rank[state] {
			state = y
		}
	}
	path := make([]int, n)
	for t := n - 1; t >= 0 && state >= 0; t-- {
		path[t] = state
		state = int(back[t*ns+state])
	}
	split := func(y int) (byte, string) {
		p, tag, _ := strings.Cut(m.names[y], ",")
		return p[0], tag
	}
	begin, nexti := 0, 0
	for i, y := range path {
		p, tag := split(y)
		switch p {
		case 'B':
			begin = i
		case 'E':
			emit(obs[begin:i+1], tag)
			nexti = i + 1
		case 'S':
			emit(obs[i:i+1], tag)
			nexti = i + 1
		}
	}
	if nexti < n {
		_, tag := split(path[nexti])
		emit(obs[nexti:], tag)
	}
}
