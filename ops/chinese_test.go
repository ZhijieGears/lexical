package ops

import "testing"

// A union group takes the longest match of its dictionaries and, between matches of one length, the first
// dictionary's, as UnionDictGroup::MatchPrefix of OpenCC 1.4.2 does
// (https://github.com/BYVoid/OpenCC/blob/ver.1.4.2/src/DictGroup.cpp).
func TestUnionGroupTakesTheLongestThenTheFirst(t *testing.T) {
	g := group{union: true, dicts: []matcher{
		NewLexicon(map[string]string{"a": "1", "ab": "2"}),
		NewLexicon(map[string]string{"ab": "3", "abc": "4"}),
		NewLexicon(map[string]string{"ab": "5"}),
	}}
	for s, want := range map[string]string{"abcd": "4", "abd": "2", "a": "1"} {
		if _, v, ok := g.match(s); !ok || v != want {
			t.Errorf("match(%q) = %q, %v; want %q", s, v, ok, want)
		}
	}
}

// Normalization and segmentation are optional in an OpenCC 1.4.2 configuration
// (https://github.com/BYVoid/OpenCC/blob/ver.1.4.2/src/Config.cpp); a match_policy this Gear does not know is refused.
func TestChineseConverterConfigurations(t *testing.T) {
	dicts := map[string]*Lexicon{"d": NewLexicon(map[string]string{"后": "後", "后来": "後來"})}
	c, err := NewChineseConverter([]byte(`{"conversion_chain": [{"dict": {"type": "group", "match_policy": "union", "dicts": [{"type": "ocd2", "file": "d.ocd2"}]}}]}`), dicts, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Convert("后来的后"); got != "後來的後" {
		t.Errorf("Convert = %q", got)
	}
	if _, err := NewChineseConverter([]byte(`{"conversion_chain": [{"dict": {"type": "group", "match_policy": "longest", "dicts": []}}]}`), dicts, false); err == nil {
		t.Error("match_policy longest: no error")
	}
}
