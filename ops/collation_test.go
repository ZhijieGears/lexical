package ops

import (
	"strings"
	"testing"
)

// HanPrimaryOf numbers the ideographs of FractionalUCA.txt's ranges one after another, in the order of the ranges.
func TestHanPrimaryOfCountsAcrossRanges(t *testing.T) {
	d := CollationData{Han: [][2]rune{{0x4e00, 0x9fff}, {0x3400, 0x4dbf}}}
	for r, want := range map[rune]int{0x4e00: 0, 0x4e01: 1, 0x9fff: 0x51ff, 0x3400: 0x5200, 0x4dbf: 0x5200 + 0x19bf} {
		if p, ok := d.HanPrimaryOf(r); !ok || p != hanPrimary(want) {
			t.Errorf("HanPrimaryOf(%U) = %x, %v; want %x", r, p, ok, hanPrimary(want))
		}
	}
	for _, r := range []rune{0x4dff, 0xa000, 0x33ff, 'a'} {
		if _, ok := d.HanPrimaryOf(r); ok {
			t.Errorf("HanPrimaryOf(%U) found outside the ranges", r)
		}
	}
}

func smallCollation() CollationData {
	return CollationData{
		Mappings: []CollationMapping{{Text: "a", CEs: []uint64{0x2800000005000500}}, {Text: "b", CEs: []uint64{0x2900000005000500}}},
		Han:      [][2]rune{{0x4e00, 0x4e01}},
		Groups: []CollationGroup{
			{Start: 0x03000000, Codes: []string{"space"}}, {Start: 0x05000000, Codes: []string{"symbol"}},
			{Start: 0x28000000, Codes: []string{"Latn"}}, {Start: 0x76000000, Codes: []string{"Hani"}}, {Start: 0xF0000000},
		},
	}
}

// NewCollation refuses a root table it cannot use, naming what is wrong.
func TestNewCollationRefusesBrokenData(t *testing.T) {
	if _, err := NewCollation(smallCollation()); err != nil {
		t.Fatalf("a small well-formed table: %v", err)
	}
	for _, c := range []struct {
		name, want string
		change     func(d *CollationData)
	}{
		{"two groups swapped", "groups out of order", func(d *CollationData) { d.Groups[1], d.Groups[2] = d.Groups[2], d.Groups[1] }},
		{"two groups at one start", "groups out of order", func(d *CollationData) { d.Groups[2].Start = d.Groups[1].Start }},
		{"one group", "groups missing", func(d *CollationData) { d.Groups = d.Groups[4:] }},
		{"two groups", "lack Hani or symbol", func(d *CollationData) { d.Groups = []CollationGroup{d.Groups[1], d.Groups[4]} }},
		{"no symbol group", "lack Hani or symbol", func(d *CollationData) { d.Groups[1].Codes = []string{"punct"} }},
		{"a mapping without elements", "no collation elements", func(d *CollationData) { d.Mappings[1].CEs = nil }},
		{"a mapping without text", "no text", func(d *CollationData) { d.Mappings[1].Text = "" }},
	} {
		d := smallCollation()
		c.change(&d)
		if _, err := NewCollation(d); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", c.name, err, c.want)
		}
	}
}

// parseCharSet reads the plain sets of CLDR's rules, characters and ranges, and refuses the UnicodeSet syntax it does
// not read.
func TestParseCharSet(t *testing.T) {
	for set, want := range map[string]string{"[a-c x]": "abcx", "[ab-]": "ab-", "[a-a]": "a", "[]": ""} {
		if got, err := parseCharSet([]rune(set)); err != nil || string(got) != want {
			t.Errorf("parseCharSet(%s) = %q, %v; want %q", set, string(got), err, want)
		}
	}
	for _, set := range []string{"[[a]]", "[a]b]", "[^a]", "[:L:]", "[\\u0041]", "[{ab}]"} {
		if _, err := parseCharSet([]rune(set)); err == nil {
			t.Errorf("parseCharSet(%s): no error", set)
		}
	}
}
