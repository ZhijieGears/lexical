package ops

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ZhijieGears/lexical/gen"
)

// LanguageID identifies the language of a text as lingua-go 1.4.0 does in its high accuracy mode
// (https://github.com/pemistahl/lingua-go/blob/v1.4.0/detector.go): rules on scripts and characters first, then
// the sum of the log probabilities of the text's n-grams under each language model. It differs in three points:
// the models stop at 4-grams (the 5-gram models hold 72% of all n-grams and add 0.5 points of accuracy on Tatoeba,
// bench/results/2026-12-05-lingua), the unigram counts are taken over the languages that have unigram
// probabilities instead of a list padded with Afrikaans, and a tie between scripts keeps every language instead of
// picking one at random.
type LanguageID struct {
	Installed Languages
	trie      *runeTrie
	start     []uint32
	entries   []uint32
	logs      []float64
}

type Languages [2]uint64

func (s Languages) Has(l int) bool { return s[l/64]&(1<<(l%64)) != 0 }
func (s *Languages) Add(l int)     { s[l/64] |= 1 << (l % 64) }

type linguaLanguage struct {
	Code    string
	scripts []int
	unique  string
}

// The scripts lingua-go 1.4.0 tells apart (alphabet.go), in its order.
const (
	scriptArabic = iota
	scriptArmenian
	scriptBengali
	scriptCyrillic
	scriptDevanagari
	scriptGeorgian
	scriptGreek
	scriptGujarati
	scriptGurmukhi
	scriptHan
	scriptHangul
	scriptHebrew
	scriptHiragana
	scriptKatakana
	scriptLatin
	scriptTamil
	scriptTelugu
	scriptThai
	scriptCount
)

var scriptTables = [scriptCount]*unicode.RangeTable{
	unicode.Arabic, unicode.Armenian, unicode.Bengali, unicode.Cyrillic, unicode.Devanagari, unicode.Georgian,
	unicode.Greek, unicode.Gujarati, unicode.Gurmukhi, unicode.Han, unicode.Hangul, unicode.Hebrew,
	unicode.Hiragana, unicode.Katakana, unicode.Latin, unicode.Tamil, unicode.Telugu, unicode.Thai,
}

var (
	latin    = []int{scriptLatin}
	cyrillic = []int{scriptCyrillic}
)

// LinguaLanguages are the languages of lingua-go 1.4.0 (language.go) in its order, with their ISO 639-1 codes,
// scripts and the characters only they use.
var LinguaLanguages = []linguaLanguage{
	{"af", latin, ""},
	{"sq", latin, ""},
	{"ar", []int{scriptArabic}, ""},
	{"hy", []int{scriptArmenian}, ""},
	{"az", latin, "Əə"},
	{"eu", latin, ""},
	{"be", cyrillic, ""},
	{"bn", []int{scriptBengali}, ""},
	{"nb", latin, ""},
	{"bs", latin, ""},
	{"bg", cyrillic, ""},
	{"ca", latin, "Ïï"},
	{"zh", []int{scriptHan}, ""},
	{"hr", latin, ""},
	{"cs", latin, "ĚěŘřŮů"},
	{"da", latin, ""},
	{"nl", latin, ""},
	{"en", latin, ""},
	{"eo", latin, "ĈĉĜĝĤĥĴĵŜŝŬŭ"},
	{"et", latin, ""},
	{"fi", latin, ""},
	{"fr", latin, ""},
	{"lg", latin, ""},
	{"ka", []int{scriptGeorgian}, ""},
	{"de", latin, "ß"},
	{"el", []int{scriptGreek}, ""},
	{"gu", []int{scriptGujarati}, ""},
	{"he", []int{scriptHebrew}, ""},
	{"hi", []int{scriptDevanagari}, ""},
	{"hu", latin, "ŐőŰű"},
	{"is", latin, ""},
	{"id", latin, ""},
	{"ga", latin, ""},
	{"it", latin, ""},
	{"ja", []int{scriptHiragana, scriptKatakana, scriptHan}, ""},
	{"kk", cyrillic, "ӘәҒғҚқҢңҰұ"},
	{"ko", []int{scriptHangul}, ""},
	{"la", latin, ""},
	{"lv", latin, "ĢģĶķĻļŅņ"},
	{"lt", latin, "ĖėĮįŲų"},
	{"mk", cyrillic, "ЃѓЅѕЌќЏџ"},
	{"ms", latin, ""},
	{"mi", latin, ""},
	{"mr", []int{scriptDevanagari}, "ळ"},
	{"mn", cyrillic, "ӨөҮү"},
	{"nn", latin, ""},
	{"fa", []int{scriptArabic}, ""},
	{"pl", latin, "ŁłŃńŚśŹź"},
	{"pt", latin, ""},
	{"pa", []int{scriptGurmukhi}, ""},
	{"ro", latin, "Țţ"},
	{"ru", cyrillic, ""},
	{"sr", cyrillic, "ЂђЋћ"},
	{"sn", latin, ""},
	{"sk", latin, "ĹĺĽľŔŕ"},
	{"sl", latin, ""},
	{"so", latin, ""},
	{"st", latin, ""},
	{"es", latin, "¿¡"},
	{"sw", latin, ""},
	{"sv", latin, ""},
	{"tl", latin, ""},
	{"ta", []int{scriptTamil}, ""},
	{"te", []int{scriptTelugu}, ""},
	{"th", []int{scriptThai}, ""},
	{"ts", latin, ""},
	{"tn", latin, ""},
	{"tr", latin, ""},
	{"uk", cyrillic, "ҐґЄєЇї"},
	{"ur", []int{scriptArabic}, ""},
	{"vi", latin, "ẰằẦầẲẳẨẩẴẵẪẫẮắẤấẠạẶặẬậỀềẺẻỂểẼẽỄễẾếỆệỈỉĨĩỊịƠơỒồỜờỎỏỔổỞởỖỗỠỡỐốỚớỘộỢợƯưỪừỦủỬửŨũỮữỨứỤụỰựỲỳỶỷỸỹỴỵ"},
	{"cy", latin, ""},
	{"xh", latin, ""},
	{"yo", latin, "ŌōṢṣ"},
	{"zu", latin, ""},
}

// charsToLanguages is charsToLanguagesMapping of lingua-go 1.4.0 (constant.go): characters a few languages share.
var charsToLanguages = []struct{ chars, codes string }{
	{"Ãã", "pt vi"},
	{"ĄąĘę", "lt pl"},
	{"Żż", "pl ro"},
	{"Îî", "fr ro"},
	{"Ññ", "eu es"},
	{"ŇňŤť", "cs sk"},
	{"Ăă", "ro vi"},
	{"İıĞğ", "az tr"},
	{"ЈјЉљЊњ", "mk sr"},
	{"ẸẹỌọ", "vi yo"},
	{"ÐðÞþ", "is tr"},
	{"Ûû", "fr hu"},
	{"Ōō", "mi yo"},
	{"ĀāĒēĪī", "lv mi yo"},
	{"Şş", "az ro tr"},
	{"Ďď", "cs ro sk"},
	{"Ćć", "bs hr pl"},
	{"Đđ", "bs hr vi"},
	{"Іі", "be kk uk"},
	{"Ìì", "it vi yo"},
	{"Øø", "nb da nn"},
	{"Ūū", "lv lt mi yo"},
	{"Ëë", "af sq nl fr"},
	{"ÈèÙù", "fr it vi yo"},
	{"Êê", "af fr pt vi"},
	{"Õõ", "et hu pt vi"},
	{"Ôô", "fr pt sk vi"},
	{"ЁёЫыЭэ", "be kk mn ru"},
	{"ЩщЪъ", "bg kk mn ru"},
	{"Òò", "ca it vi yo"},
	{"Ææ", "nb da is nn"},
	{"Åå", "nb da nn sv"},
	{"Ýý", "cs is sk tr vi"},
	{"Ää", "et fi de sk sv"},
	{"Àà", "ca fr it pt vi"},
	{"Ââ", "fr pt ro tr vi"},
	{"Üü", "az ca et de hu es tr"},
	{"ČčŠšŽž", "bs cs hr lv lt sk sl"},
	{"Çç", "sq az eu ca fr pt tr"},
	{"Öö", "az et fi de hu is sv tr"},
	{"Óó", "ca hu is ga pl pt sk es vi yo"},
	{"ÁáÍíÚú", "ca cs is ga hu pt sk es vi yo"},
	{"Éé", "ca cs fr hu is ga it pt sk es vi yo"},
}

var errLinguaData = errors.New("lingua data")

type linguaTable struct {
	index          map[string]int
	zh, ja         int
	scriptLanguage [scriptCount]int
	shared         []struct {
		chars     string
		languages []int
	}
}

var linguaTables = lazy[*linguaTable]{build: buildLinguaTables}

func buildLinguaTables() *linguaTable {
	t := &linguaTable{index: map[string]int{}}
	for i, l := range LinguaLanguages {
		t.index[l.Code] = i
	}
	t.zh, t.ja = t.index["zh"], t.index["ja"]
	for s := range scriptCount {
		t.scriptLanguage[s] = unknown
		for l, lang := range LinguaLanguages {
			if slices.Contains(lang.scripts, s) {
				if t.scriptLanguage[s] == unknown {
					t.scriptLanguage[s] = l
				} else {
					t.scriptLanguage[s] = -2
				}
			}
		}
		if t.scriptLanguage[s] == -2 {
			t.scriptLanguage[s] = unknown
		}
	}
	for _, m := range charsToLanguages {
		var ls []int
		for _, c := range strings.Fields(m.codes) {
			ls = append(ls, t.index[c])
		}
		t.shared = append(t.shared, struct {
			chars     string
			languages []int
		}{m.chars, ls})
	}
	return t
}

// LinguaLanguage gives the index of a language by its ISO 639-1 code.
func LinguaLanguage(code string) (int, bool) {
	i, ok := linguaTables.get().index[code]
	return i, ok
}

const maxOrder = 4

// LanguageModel is the package of one language, the lingua-go v1.4.0 models: rows of its probabilities, one per line,
// and of its n-grams in byte order, "<n-gram> <line of its probability>" per line. Row gives the kind and the text of
// one of its Rows rows.
type LanguageModel struct {
	Code string
	Rows int
	Row  func(row int) (kind, value string)
}

// gramReader reads the n-grams of one model in order, one row at a time, so that merging the models holds one row of
// each instead of all of them.
type gramReader struct {
	model LanguageModel
	lang  int
	probs []uint32
	rows  []int
	text  string
	gram  string
	prob  uint32
}

// next reads the following n-gram into gram and prob; false at the end of the model.
func (r *gramReader) next() (bool, error) {
	for r.text == "" {
		if len(r.rows) == 0 {
			return false, nil
		}
		_, r.text = r.model.Row(r.rows[0])
		r.rows = r.rows[1:]
	}
	line, rest, _ := strings.Cut(r.text, "\n")
	r.text = rest
	gram, index, _ := strings.Cut(line, " ")
	i, err := strconv.Atoi(index)
	if gram == "" || utf8.RuneCountInString(gram) > maxOrder || gram <= r.gram || err != nil || i < 0 || i >= len(r.probs) {
		return false, fmt.Errorf("%w: %s n-grams: line %q", errLinguaData, r.model.Code, line)
	}
	r.gram, r.prob = gram, r.probs[i]
	return true, nil
}

// An entry holds a language index above the low 24 bits and a probability index in them; maxProbabilities is the most
// that fit, a variable so that a test can lower it.
var maxProbabilities = 1<<24 - 1

func NewLanguageID(models []LanguageModel) (*LanguageID, error) {
	id := &LanguageID{}
	if len(models) == 0 {
		return nil, fmt.Errorf("%w: no language installed", errLinguaData)
	}
	logIndex := map[float64]uint32{}
	readers := make([]*gramReader, 0, len(models))
	for _, m := range models {
		l, ok := linguaTables.get().index[m.Code]
		if !ok || id.Installed.Has(l) {
			return nil, fmt.Errorf("%w: language %q", errLinguaData, m.Code)
		}
		id.Installed.Add(l)
		r := &gramReader{model: m, lang: l}
		for row := range m.Rows {
			kind, value := m.Row(row)
			switch kind {
			case "probabilities":
				for line := range strings.Lines(value) {
					p, err := strconv.ParseFloat(strings.TrimSuffix(line, "\n"), 64)
					if err != nil || p <= 0 || p > 1 {
						return nil, fmt.Errorf("%w: %s probability %q", errLinguaData, m.Code, line)
					}
					g, ok := logIndex[p]
					if !ok {
						g = uint32(len(id.logs)) //nolint:gosec // at most maxProbabilities, checked below
						logIndex[p] = g
						id.logs = append(id.logs, math.Log(p))
					}
					r.probs = append(r.probs, g)
				}
			case "ngrams":
				r.rows = append(r.rows, row)
			}
		}
		if len(id.logs) > maxProbabilities {
			return nil, fmt.Errorf("%w: %d probabilities", errLinguaData, len(id.logs))
		}
		ok, err := r.next()
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, fmt.Errorf("%w: %s has no n-grams", errLinguaData, m.Code)
		}
		readers = append(readers, r)
	}
	trie := newTrieBuilder()
	err := mergeGrams(readers, func(r *gramReader, first bool) {
		if first {
			trie.add(r.gram)
			id.start = append(id.start, uint32(len(id.entries))) //nolint:gosec // a few million n-grams
		}
		id.entries = append(id.entries, uint32(r.lang)<<24|r.prob) //nolint:gosec // a language index, under 1<<8
	})
	if err != nil {
		return nil, err
	}
	id.start = append(id.start, uint32(len(id.entries))) //nolint:gosec // a few million n-grams
	id.entries, id.start = slices.Clip(id.entries), slices.Clip(id.start)
	id.trie = trie.done()
	return id, nil
}

// mergeGrams calls entry for the n-grams of all readers in byte order, first true for the first reader that has the
// n-gram.
func mergeGrams(readers []*gramReader, entry func(r *gramReader, first bool)) error {
	h := readers
	// The heap is container/heap's of Go 1.27 written out.
	// equivalent mutant: CONDITIONALS_BOUNDARY: models tied on an n-gram need no order, each has it once
	less := func(a, b int) bool { return h[a].gram < h[b].gram }
	down := func(i int) {
		for {
			c := 2*i + 1
			if c >= len(h) {
				return
			}
			if c+1 < len(h) && less(c+1, c) {
				c++
			}
			if !less(c, i) {
				return
			}
			h[i], h[c] = h[c], h[i]
			i = c
		}
	}
	// equivalent mutant: ARITHMETIC_BASE, INVERT_NEGATIVES: a start past n/2-1 only sifts leaves, which do not move
	for i := len(h)/2 - 1; i >= 0; i-- {
		down(i)
	}
	// An n-gram is never empty, so the first one differs from last.
	last := ""
	for len(h) > 0 {
		r := h[0]
		entry(r, r.gram != last)
		last = r.gram
		more, err := r.next()
		if err != nil {
			return err
		}
		if !more {
			h[0] = h[len(h)-1]
			h = h[:len(h)-1]
		}
		down(0)
	}
	return nil
}

func isScript(s int, word string) bool {
	for _, r := range word {
		if !unicode.Is(scriptTables[s], r) {
			return false
		}
	}
	return true
}

func isSingle(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hangul, unicode.Hiragana, unicode.Katakana)
}

// words are the matches of lingua-go 1.4.0's letters pattern in the lowercased text: one Han, Hangul, Hiragana
// or Katakana character, else a run of letters.
func words(text string) []string {
	text = strings.ToLower(text)
	var out []string
	for i := 0; i < len(text); {
		r, n := utf8.DecodeRuneInString(text[i:])
		switch {
		case isSingle(r):
			out = append(out, text[i:i+n])
			i += n
		case unicode.IsLetter(r):
			j := i + n
			for j < len(text) { // equivalent mutant: CONDITIONALS_BOUNDARY: past the end the rune is RuneError, no letter
				r, m := utf8.DecodeRuneInString(text[j:])
				if !unicode.IsLetter(r) {
					break
				}
				j += m
			}
			out = append(out, text[i:j])
			i = j
		default:
			i += n
		}
	}
	return out
}

// unknown is no language and no script: past every index of both.
const unknown = math.MaxInt

// mostCounted gives the key with the highest count, unknown when none or a tie; every count is 1 or more.
func mostCounted(counts map[int]int) int {
	best, bestN, second := unknown, 0, 0
	for k, n := range counts {
		switch {
		case n > bestN: // equivalent mutant: CONDITIONALS_BOUNDARY: a tie for the most leaves bestN == second either way
			best, second, bestN = k, bestN, n
		case n > second: // equivalent mutant: CONDITIONALS_BOUNDARY: second only tells whether bestN is tied
			second = n
		}
	}
	if bestN == second {
		return unknown
	}
	return best
}

// byRules is detectLanguageWithRules of lingua-go 1.4.0: each word votes for the language whose script or unique characters it uses.
func byRules(ws []string, among Languages) int {
	t := linguaTables.get()
	single := map[int]int{}
	for s, l := range t.scriptLanguage {
		if l != unknown && among.Has(l) {
			single[s] = l
		}
	}
	total := map[int]int{}
	for _, w := range ws {
		votes := map[int]int{}
		for _, r := range w {
			matched := false
			for s, l := range single {
				if unicode.Is(scriptTables[s], r) {
					votes[l]++
					matched = true
					break
				}
			}
			if matched {
				continue
			}
			// Han and kana are words of one character (words), so a word never votes for Chinese and Japanese together, and
			// kana vote for Japanese above when it is among the languages; lingua-go's vote for Japanese otherwise would be
			// dropped below, as for any language not among them.
			switch {
			case unicode.Is(unicode.Han, r):
				votes[t.zh]++ // equivalent mutant: INCREMENT_DECREMENT: a Han word is one character, its only vote
			case unicode.In(r, unicode.Latin, unicode.Cyrillic, unicode.Devanagari):
				for l, lang := range LinguaLanguages {
					if among.Has(l) && strings.ContainsRune(lang.unique, r) {
						votes[l]++
					}
				}
			}
		}
		vote := unknown
		switch {
		case len(votes) == 0:
		case len(votes) == 1:
			for l := range votes {
				vote = l
			}
		default:
			vote = mostCounted(votes)
		}
		if vote != unknown && !among.Has(vote) {
			vote = unknown
		}
		total[vote]++
	}
	if float64(total[unknown]) < float64(len(ws))*0.5 {
		delete(total, unknown)
	}
	switch len(total) {
	case 0:
		return unknown
	case 1:
		for l := range total {
			return l
		}
	case 2:
		_, zh := total[t.zh]
		_, ja := total[t.ja]
		if zh && ja {
			return t.ja
		}
	}
	return mostCounted(total)
}

// byScript is filterLanguagesByRules of lingua-go 1.4.0: the languages of the script most words are written in, narrowed to those
// sharing characters with at least half of the words.
func byScript(ws []string, among Languages) Languages {
	counts := map[int]int{}
	for _, w := range ws {
		for s := range scriptCount {
			if isScript(s, w) {
				counts[s]++
				break
			}
		}
	}
	script := mostCounted(counts)
	if len(counts) == 0 || script == unknown {
		return among
	}
	var filtered Languages
	for l, lang := range LinguaLanguages {
		if among.Has(l) && slices.Contains(lang.scripts, script) {
			filtered.Add(l)
		}
	}
	shared := map[int]int{}
	for _, m := range linguaTables.get().shared {
		for _, w := range ws {
			for _, c := range m.chars {
				if strings.ContainsRune(w, c) {
					for _, l := range m.languages {
						if filtered.Has(l) {
							shared[l]++
						}
					}
				}
			}
		}
	}
	var subset Languages
	for l, n := range shared {
		if float64(n) >= float64(len(ws))*0.5 {
			subset.Add(l)
		}
	}
	if subset != (Languages{}) {
		return subset
	}
	return filtered
}

func (s Languages) only() (int, bool) {
	l := unknown
	for i := range LinguaLanguages {
		if s.Has(i) {
			if l != unknown {
				return unknown, false
			}
			l = i
		}
	}
	return l, l != unknown
}

func ngrams(ws []string, n int) [][]rune {
	seen := map[string]bool{}
	var out [][]rune
	for _, w := range ws {
		rs := []rune(w)
		for i := 0; i+n <= len(rs); i++ {
			if g := string(rs[i : i+n]); !seen[g] {
				seen[g] = true
				out = append(out, rs[i:i+n])
			}
		}
	}
	return out
}

func (id *LanguageID) Detect(text string, among Languages) (int, bool) {
	ws := words(text)
	if len(ws) == 0 {
		return unknown, false
	}
	if l := byRules(ws, among); l != unknown {
		return l, true
	}
	filtered := byScript(ws, among)
	if l, ok := filtered.only(); ok {
		return l, true
	}
	chars := 0
	for _, w := range ws {
		chars += utf8.RuneCountInString(w)
	}
	orders := []int{1, 2, 3, 4}
	if chars >= 120 {
		orders = []int{3}
	}
	n := len(LinguaLanguages)
	sums := make([]float64, n)
	found := make([]bool, n)
	var unigramCounts []int
	for _, order := range orders {
		orderSum := make([]float64, n)
		var unigramHits [][]bool
		for _, g := range ngrams(ws, order) {
			var done Languages
			var hit []bool
			if order == 1 {
				hit = make([]bool, n)
			}
			for _, key := range id.prefixes(g) {
				for _, e := range id.entries[id.start[key]:id.start[key+1]] {
					l := int(e >> 24)
					if !filtered.Has(l) || done.Has(l) {
						continue
					}
					done.Add(l)
					orderSum[l] += id.logs[e&(1<<24-1)]
					if hit != nil {
						hit[l] = true
					}
				}
			}
			if hit != nil {
				unigramHits = append(unigramHits, hit)
			}
		}
		someFound := false
		for l := range n {
			if orderSum[l] < 0 { // equivalent mutant: CONDITIONALS_BOUNDARY: a sum of 0 has no unigram hit (none has probability 1) and scores 0, skipped
				sums[l] += orderSum[l]
				found[l] = true
				someFound = true
			}
		}
		if order == 1 {
			unigramCounts = make([]int, n)
			for _, hit := range unigramHits {
				for l := range n {
					// equivalent mutant: CONDITIONALS_BOUNDARY: no unigram has probability 1, so a hit makes the sum negative
					if hit[l] && (!someFound || orderSum[l] < 0) {
						unigramCounts[l]++
					}
				}
			}
		}
	}
	// bestScore and secondScore are set when the first language is taken.
	best := unknown
	var bestScore, secondScore float64
	for l := range n {
		// A language found has a negative sum, so a score below 0.
		if !found[l] {
			continue
		}
		score := sums[l]
		// equivalent mutant: CONDITIONALS_BOUNDARY: a model with an n-gram has its letters, so a language found has a unigram hit
		if unigramCounts != nil && unigramCounts[l] > 0 {
			score /= float64(unigramCounts[l])
		}
		switch {
		case best == unknown || score > bestScore:
			best, bestScore, secondScore = l, score, bestScore
		case score > secondScore: // equivalent mutant: CONDITIONALS_BOUNDARY: an equal score leaves secondScore as it is
			secondScore = score
		}
	}
	if best == unknown || bestScore == secondScore {
		return unknown, false
	}
	return best, true
}

func (id *LanguageID) prefixes(g []rune) []int32 {
	var keys [maxOrder]int32
	k := 0
	node := 0
	for _, r := range g {
		var ok bool
		if node, ok = id.trie.child(node, r); !ok {
			break
		}
		if v := id.trie.value[node]; v >= 0 {
			keys[k] = v
			k++
		}
	}
	slices.Reverse(keys[:k])
	return keys[:k]
}

func (id *LanguageID) Among(codes []gen.DetectableLanguage) (Languages, bool) {
	if len(codes) == 0 {
		return id.Installed, true
	}
	var s Languages
	for _, c := range codes {
		l, ok := linguaTables.get().index[string(c)]
		if !ok || !id.Installed.Has(l) {
			return s, false
		}
		s.Add(l)
	}
	return s, true
}

func (id *LanguageID) Result(among Languages, v string) gen.DetectLanguageResult {
	l, ok := id.Detect(v, among)
	if !ok {
		return gen.DetectLanguageResult{Reason: gen.NewOptDetectLanguageResultReason(gen.DetectLanguageResultReasonUndetermined)}
	}
	return gen.DetectLanguageResult{Language: gen.NewOptDetectableLanguage(gen.DetectableLanguage(LinguaLanguages[l].Code))}
}
