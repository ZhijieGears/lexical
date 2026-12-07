package ops

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/language"
	"golang.org/x/text/unicode/norm"

	"github.com/ZhijieGears/lexical/gen"
)

type DateLocaleData struct {
	Order  string
	Months map[string]int
	Labels map[string]byte
	Ignore map[string]bool
}

type dateEntry struct {
	text  string
	kind  byte
	month int
	field byte
}

type dateLocale struct {
	order   string
	entries map[rune][]dateEntry
}

type Dates struct {
	read  func(locale string) (DateLocaleData, bool)
	mu    sync.Mutex
	built map[string]*dateLocale
}

func NewDates(read func(locale string) (DateLocaleData, bool)) *Dates {
	return &Dates{read: read, built: map[string]*dateLocale{}}
}

func CanonicalDateText(s string) string {
	s = strings.ToLower(norm.NFKC.String(s))
	var b strings.Builder
	b.Grow(len(s))
	const (
		none = iota
		letter
		digit
	)
	last, space := none, false
	for _, r := range s {
		kind := none
		switch {
		case r >= '0' && r <= '9': // equivalent mutant: CONDITIONALS_BOUNDARY: '0' and '9' are Nd, read as the same digit below
			kind = digit
		case unicode.Is(unicode.Nd, r):
			v, _ := digitValue(r)
			r = '0' + v
			kind = digit
		case unicode.IsLetter(r) || unicode.Is(unicode.M, r) && last == letter:
			kind = letter
		}
		if kind == none {
			space = last != none
			continue
		}
		if last != none && (space || kind != last) {
			b.WriteByte(' ')
		}
		b.WriteRune(r)
		last, space = kind, false
	}
	return b.String()
}

// locale gives the names of the first of a tag's locales the table has, as resolve lists them; root (und) is always
// in the table (cldr-json 48.0.0).
func (d *Dates) locale(names []string) *dateLocale {
	d.mu.Lock()
	defer d.mu.Unlock()
	var data DateLocaleData
	name := ""
	for _, n := range names {
		if l, ok := d.built[n]; ok {
			if l != nil {
				return l
			}
			continue
		}
		var found bool
		if data, found = d.read(n); found {
			name = n
			break
		}
		if len(d.built) < 4096 {
			d.built[n] = nil
		}
	}
	if name == "" {
		return nil
	}
	l := &dateLocale{order: data.Order, entries: map[rune][]dateEntry{}}
	add := func(e dateEntry) {
		r, _ := utf8.DecodeRuneInString(e.text)
		l.entries[r] = append(l.entries[r], e)
	}
	for t, m := range data.Months {
		add(dateEntry{text: t, kind: 'm', month: m})
	}
	for t, f := range data.Labels {
		if _, month := data.Months[t]; !month {
			add(dateEntry{text: t, kind: 'l', field: f})
		}
	}
	for t := range data.Ignore {
		_, month := data.Months[t]
		_, label := data.Labels[t]
		if !month && !label {
			add(dateEntry{text: t, kind: 'i'})
		}
	}
	addStripped(data, add)
	for _, es := range l.entries {
		slices.SortFunc(es, func(a, b dateEntry) int { return len(b.text) - len(a.text) })
	}
	d.built[name] = l
	return l
}

func addStripped(data DateLocaleData, add func(dateEntry)) {
	months := map[string]map[int]bool{}
	ignored := map[string]bool{}
	for t, m := range data.Months {
		if s := stripDiacritics(t); s != t {
			if months[s] == nil {
				months[s] = map[int]bool{}
			}
			months[s][m] = true
		}
	}
	for t := range data.Ignore {
		if s := stripDiacritics(t); s != t {
			ignored[s] = true
		}
	}
	exact := func(s string) bool {
		_, m := data.Months[s]
		_, l := data.Labels[s]
		return m || l || data.Ignore[s]
	}
	for s, ms := range months {
		if len(ms) == 1 && !ignored[s] && !exact(s) {
			for m := range ms {
				add(dateEntry{text: s, kind: 'm', month: m})
			}
		}
	}
	for s := range ignored {
		if months[s] == nil && !exact(s) {
			add(dateEntry{text: s, kind: 'i'})
		}
	}
}

// stripDiacritics removes the marks of the Combining Diacritical Marks block (U+0300–U+036F) after canonical
// decomposition (https://www.unicode.org/charts/PDF/U0300.pdf).
func stripDiacritics(s string) string {
	d := norm.NFD.String(s)
	out := strings.Map(func(r rune) rune {
		if r >= 0x300 && r <= 0x36f {
			return -1
		}
		return r
	}, d)
	if out == d {
		return s
	}
	return norm.NFC.String(out)
}

// resolve lists the locales to look up for a tag: language, the script when it is not the language's likely script,
// and the region, falling back by truncation to the language and then to the root (UTS #35 part 1, section 4.1.3).
func resolveDates(tag language.Tag) []string {
	base, script, region := tag.Raw()
	lang := base.String()
	parts := []string{lang}
	if script.String() == "Zzzz" {
		script, _ = tag.Script()
	}
	if likely, _ := language.Make(lang).Script(); script != likely {
		parts = append(parts, script.String())
	}
	if region.String() != "ZZ" {
		parts = append(parts, region.String())
	}
	var out []string
	for name := strings.Join(parts, "-"); ; {
		out = append(out, name)
		k := strings.LastIndexByte(name, '-')
		// equivalent mutant: CONDITIONALS_BOUNDARY: k is never 0, the language subtag is never empty (RFC 5646 2.1)
		if k < 0 {
			break
		}
		name = name[:k]
	}
	return append(out, "und")
}

type DateOptions struct {
	Language  string
	Reference time.Time
}

type dateNumber struct {
	value, digits int
	label         byte
}

// Normalize reads one written date and gives it in ISO 8601: YYYY-MM-DD, or YYYY-MM and YYYY when the value has no
// day or no month.
func (d *Dates) Normalize(o DateOptions, s string) gen.DateResult {
	tag, _ := language.Parse(o.Language)
	l := d.locale(resolveDates(tag))
	fail := func(r gen.DateResultReason) gen.DateResult {
		return gen.DateResult{Reason: gen.NewOptDateResultReason(r)}
	}
	text := CanonicalDateText(s)
	var nums []dateNumber
	month := 0
	for i := 0; i < len(text); {
		if text[i] == ' ' {
			i++
			continue
		}
		if c := text[i]; c >= '0' && c <= '9' && !l.monthAt(text, i) {
			j := i
			v := 0
			for j < len(text) && text[j] >= '0' && text[j] <= '9' {
				if v < 100000 { // equivalent mutant: CONDITIONALS_BOUNDARY: a value of 100000 or more is no year, month or day
					v = v*10 + int(text[j]-'0')
				}
				j++
			}
			nums = append(nums, dateNumber{value: v, digits: j - i})
			i = j
			continue
		}
		e, ok := l.match(text, i)
		if !ok {
			return fail(gen.DateResultReasonUnrecognized)
		}
		switch e.kind {
		case 'm':
			if month != 0 {
				return fail(gen.DateResultReasonUnrecognized)
			}
			month = e.month
		case 'l':
			if len(nums) == 0 || nums[len(nums)-1].label != 0 {
				return fail(gen.DateResultReasonUnrecognized)
			}
			nums[len(nums)-1].label = e.field
		}
		i += len(e.text)
	}
	return assignDate(l.order, o.Reference, month, nums)
}

func (l *dateLocale) monthAt(text string, i int) bool {
	e, ok := l.match(text, i)
	return ok && e.kind == 'm'
}

func (l *dateLocale) match(text string, i int) (dateEntry, bool) {
	r, _ := utf8.DecodeRuneInString(text[i:])
	for _, e := range l.entries[r] {
		if !strings.HasPrefix(text[i:], e.text) {
			continue
		}
		end := i + len(e.text)
		if end == len(text) || text[end] == ' ' {
			return e, true
		}
		last, _ := utf8.DecodeLastRuneInString(e.text)
		next, _ := utf8.DecodeRuneInString(text[end:])
		if unspaced(last) && unspaced(next) {
			return e, true
		}
	}
	return dateEntry{}, false
}

// unspaced: scripts written without spaces between words (classes ID and SA of https://www.unicode.org/reports/tr14/).
func unspaced(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Hangul, unicode.Thai, unicode.Lao,
		unicode.Khmer, unicode.Myanmar)
}

func assignDate(order string, ref time.Time, month int, nums []dateNumber) gen.DateResult {
	fail := func(r gen.DateResultReason) gen.DateResult {
		return gen.DateResult{Reason: gen.NewOptDateResultReason(r)}
	}
	fields := map[byte]int{}
	if month != 0 {
		fields['M'] = month
	}
	set := func(f byte, v int) bool {
		if _, dup := fields[f]; dup {
			return false
		}
		fields[f] = v
		return true
	}
	var rest []dateNumber
	yearFirst := false
	for i, n := range nums {
		switch {
		case n.label != 0:
			if !set(n.label, n.value) || n.label == 'y' && n.digits <= 2 {
				return fail(gen.DateResultReasonUnrecognized)
			}
		case n.digits >= 3:
			if !set('y', n.value) {
				return fail(gen.DateResultReasonUnrecognized)
			}
			yearFirst = i == 0
		default:
			rest = append(rest, n)
		}
	}
	if yearFirst && order[0] != 'y' {
		// ISO 8601 order after a leading four-digit year, as every locale reads 2026-12-04.
		order = "yMd"
	}
	for _, n := range rest {
		var f byte
		for i := range len(order) {
			if _, ok := fields[order[i]]; !ok {
				f = order[i]
				break
			}
		}
		if f == 0 {
			return fail(gen.DateResultReasonUnrecognized)
		}
		v := n.value
		if f == 'y' {
			v = twoDigitYear(ref, v)
		}
		fields[f] = v
	}
	y, hasY := fields['y']
	m, hasM := fields['M']
	day, hasD := fields['d']
	switch {
	case !hasY && (hasM || hasD):
		return fail(gen.DateResultReasonNoYear)
	case !hasY || hasD && !hasM:
		return fail(gen.DateResultReasonUnrecognized)
	case y < 1 || y > 9999 || hasM && (m < 1 || m > 12):
		return fail(gen.DateResultReasonInvalidDate)
	case !hasM:
		return gen.DateResult{Date: gen.NewOptString(fmt.Sprintf("%04d", y))}
	case !hasD:
		return gen.DateResult{Date: gen.NewOptString(fmt.Sprintf("%04d-%02d", y, m))}
	}
	if day < 1 || day > time.Date(y, time.Month(m)+1, 0, 0, 0, 0, 0, time.UTC).Day() {
		return fail(gen.DateResultReasonInvalidDate)
	}
	return gen.DateResult{Date: gen.NewOptString(fmt.Sprintf("%04d-%02d-%02d", y, m, day))}
}

// twoDigitYear reads a year of one or two digits as ICU 78.3's SimpleDateFormat does: within the hundred years that
// start 80 years before the reference day.
func twoDigitYear(ref time.Time, yy int) int {
	start := ref.Year() - 80
	y := start/100*100 + yy
	if yy < start%100 {
		y += 100
	}
	return y
}
