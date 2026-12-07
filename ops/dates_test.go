package ops

import (
	"fmt"
	"testing"
)

func TestDatesRememberAbsentLocalesUpToABound(t *testing.T) {
	reads := map[string]int{}
	d := NewDates(func(locale string) (DateLocaleData, bool) {
		reads[locale]++
		return DateLocaleData{Order: "ymd"}, locale == "und"
	})
	for range 2 {
		if d.locale([]string{"xx", "und"}) == nil {
			t.Fatal("no names for und")
		}
	}
	if reads["xx"] != 1 || reads["und"] != 1 {
		t.Errorf("read xx %d and und %d times, want once each", reads["xx"], reads["und"])
	}
	for i := len(d.built); i < 4096; i++ {
		d.locale([]string{fmt.Sprint("x", i), "und"})
	}
	for range 2 {
		d.locale([]string{"yy", "und"})
	}
	if reads["yy"] != 2 {
		t.Errorf("past 4096 remembered names, yy was read %d times, want every time (2)", reads["yy"])
	}
}

// entriesOf lists the names a locale's data gives, each as its kinds: m<month>, l, or i.
func entriesOf(t *testing.T, data DateLocaleData) map[string][]string {
	t.Helper()
	d := NewDates(func(string) (DateLocaleData, bool) { return data, true })
	l := d.locale([]string{"xx"})
	out := map[string][]string{}
	for _, es := range l.entries {
		for _, e := range es {
			k := string(e.kind)
			if e.kind == 'm' {
				k += fmt.Sprint(e.month)
			}
			out[e.text] = append(out[e.text], k)
		}
	}
	return out
}

// A word is one kind of name: a month before a label before an ignored word; a month or ignored word without its
// diacritics is added only when it stands for one month, clashes with no stripped ignored word and is no name already.
func TestDateNamesTakeOneKindEach(t *testing.T) {
	got := entriesOf(t, DateLocaleData{
		Months: map[string]int{"mai": 5, "março": 3, "márz": 3, "jún": 6, "jûn": 7, "dé": 12, "fé": 2, "gé": 1, "séc": 9, "sec": 10},
		Labels: map[string]byte{"mai": 'y', "marco": 'd'},
		Ignore: map[string]bool{"mai": true, "le": true, "dé": true, "fe": true, "gè": true, "hé": true, "ün": true},
	})
	want := map[string][]string{
		"mai": {"m5"}, "março": {"m3"}, "márz": {"m3"}, "marz": {"m3"}, "jún": {"m6"}, "jûn": {"m7"},
		"dé": {"m12"}, "fé": {"m2"}, "gé": {"m1"}, "marco": {"l"}, "le": {"i"}, "fe": {"i"}, "gè": {"i"},
		"hé": {"i"}, "he": {"i"}, "ün": {"i"}, "un": {"i"}, "séc": {"m9"}, "sec": {"m10"},
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("names\n got %v\nwant %v", got, want)
	}
}

// stripDiacritics removes exactly the block U+0300–U+036F.
func TestStripDiacriticsTakesTheWholeBlockOnly(t *testing.T) {
	for in, want := range map[string]string{"è": "e", "aͯ": "a", "aͰ": "aͰ", "a˿": "a˿", "ő": "o"} {
		if got := stripDiacritics(in); got != want {
			t.Errorf("stripDiacritics(%+q) = %+q, want %+q", in, got, want)
		}
	}
}

// A name matches where a space or the end follows it, or where it and the next character are both of scripts written
// without spaces.
func TestDateNameMatchNeedsABoundary(t *testing.T) {
	l := entriesLocale(DateLocaleData{Labels: map[string]byte{"年": 'y', "ab": 'd'}})
	for text, want := range map[string]bool{"年": true, "年 ab": true, "年月": true, "年ab": false, "abc": false, "ab年": false} {
		if _, ok := l.match(text, 0); ok != want {
			t.Errorf("match(%q) = %v, want %v", text, ok, want)
		}
	}
}

func entriesLocale(data DateLocaleData) *dateLocale {
	return NewDates(func(string) (DateLocaleData, bool) { return data, true }).locale([]string{"xx"})
}
