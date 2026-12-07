package ops

import (
	"strings"
	"testing"
)

func model(code, probs string, grams ...string) LanguageModel {
	rows := [][2]string{{"probabilities", probs}}
	if len(grams) > 0 {
		rows = append(rows, [2]string{"ngrams", strings.Join(grams, "\n") + "\n"})
	}
	return LanguageModel{Code: code, Rows: len(rows), Row: func(row int) (kind, value string) { return rows[row][0], rows[row][1] }}
}

func TestNewLanguageIDRefusesMalformedModels(t *testing.T) {
	valid := model("en", "0.5\n1\n", "a 0", "abcd 1")
	if _, err := NewLanguageID([]LanguageModel{valid}); err != nil {
		t.Fatalf("a well-formed model: %v", err)
	}
	for name, models := range map[string][]LanguageModel{
		"no language":                     nil,
		"a language lingua-go lacks":      {model("xx", "0.5\n", "a 0")},
		"a language twice":                {valid, valid},
		"a probability of 0":              {model("en", "0\n", "a 0")},
		"a probability over 1":            {model("en", "1.5\n", "a 0")},
		"a probability that is no number": {model("en", "x\n", "a 0")},
		"an empty n-gram":                 {model("en", "0.5\n", " 0")},
		"a five-gram":                     {model("en", "0.5\n", "abcde 0")},
		"n-grams out of order":            {model("en", "0.5\n", "b 0", "a 0")},
		"an n-gram twice":                 {model("en", "0.5\n", "a 0", "a 0")},
		"an index that is no number":      {model("en", "0.5\n", "a x")},
		"a negative index":                {model("en", "0.5\n", "a -1")},
		"an index past the probabilities": {model("en", "0.5\n", "a 1")},
		"no n-grams":                      {model("en", "0.5\n")},
	} {
		if _, err := NewLanguageID(models); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestDetectWhateverOrderTheModelsComeIn(t *testing.T) {
	id, err := NewLanguageID([]LanguageModel{
		model("en", "0.9\n", "b 0"),
		model("de", "0.5\n0.1\n", "a 0", "b 1"),
	})
	if err != nil {
		t.Fatal(err)
	}
	for text, want := range map[string]string{"a": "de", "b": "en"} {
		l, ok := id.Detect(text, id.Installed)
		if got := LinguaLanguages[l].Code; !ok || got != want {
			t.Errorf("Detect(%q) = %s, %v; want %s", text, got, ok, want)
		}
	}
}

// The probabilities of all languages together are at most maxProbabilities.
func TestNewLanguageIDRefusesMoreProbabilitiesThanFit(t *testing.T) {
	defer func(m int) { maxProbabilities = m }(maxProbabilities)
	maxProbabilities = 2
	if _, err := NewLanguageID([]LanguageModel{model("en", "0.5\n1\n", "a 0")}); err != nil {
		t.Errorf("as many probabilities as fit: %v", err)
	}
	if _, err := NewLanguageID([]LanguageModel{model("en", "0.5\n1\n", "a 0"), model("de", "0.25\n", "a 0")}); err == nil {
		t.Error("one probability more than fit: no error")
	}
}

// Two languages equally likely leave the text undetermined, as one model alone or a likelier one does not.
func TestDetectLeavesATieUndetermined(t *testing.T) {
	id, err := NewLanguageID([]LanguageModel{model("en", "0.5\n", "a 0"), model("de", "0.5\n0.25\n", "a 0", "b 1")})
	if err != nil {
		t.Fatal(err)
	}
	if l, ok := id.Detect("a", id.Installed); ok {
		t.Errorf("Detect(a), equally likely in en and de, = %s", LinguaLanguages[l].Code)
	}
	if l, ok := id.Detect("b", id.Installed); !ok || LinguaLanguages[l].Code != "de" {
		t.Errorf("Detect(b), only in de, = %v, %v", l, ok)
	}
}
