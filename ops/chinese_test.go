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
