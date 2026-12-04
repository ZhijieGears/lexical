package ops

import "testing"

func TestSyllableStyles(t *testing.T) {
	for syl, want := range map[string][styleCount]string{
		"zhōng": {"zhōng", "zhong1", "zhong", "z"},
		"lǘ":    {"lǘ", "lü2", "lü", "l"},
		"ế":     {"ế", "ê2", "ê", "e"},
		"m̄":    {"m̄", "m1", "m", "m"},
		"ǹg":    {"ǹg", "ng4", "ng", "n"},
		"de":    {"de", "de5", "de", "d"},
	} {
		if got := syllableStyles(syl); got != want {
			t.Errorf("%s: got %q, want %q", syl, got, want)
		}
	}
}
