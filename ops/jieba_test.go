package ops

import (
	"slices"
	"testing"
)

func jiebaRows(extra ...[3]string) func(each func(kind, key, value string) error) error {
	rows := append([][3]string{{"word", "我", "1 r"}, {"posseg-start", "S,r", "-1"}}, extra...)
	return func(each func(kind, key, value string) error) error {
		for _, r := range rows {
			if err := each(r[0], r[1], r[2]); err != nil {
				return err
			}
		}
		return nil
	}
}

// The finalseg states are the single letters B, M, E, S; anything else is malformed data.
func TestNewJiebaRefusesUnknownStates(t *testing.T) {
	if _, err := NewJieba(jiebaRows([3]string{"finalseg-start", "S", "-1"}, [3]string{"finalseg-trans", "B|E", "-1"})); err != nil {
		t.Fatalf("well-formed rows: %v", err)
	}
	for _, r := range [][3]string{
		{"finalseg-start", "", "-1"}, {"finalseg-start", "BM", "-1"}, {"finalseg-start", "X", "-1"},
		{"finalseg-trans", "B|X", "-1"}, {"finalseg-emit", "B|ab", "-1"},
	} {
		if _, err := NewJieba(jiebaRows(r)); err == nil {
			t.Errorf("%q: no error", r)
		}
	}
}

// A dictionary and the part-of-speech model are required: no word, words of total frequency 0, or no posseg state is
// malformed data.
func TestNewJiebaRefusesMissingModels(t *testing.T) {
	for name, rows := range map[string][][3]string{
		"no word":         {{"posseg-start", "S,r", "-1"}},
		"frequency 0":     {{"word", "我", "0 r"}, {"posseg-start", "S,r", "-1"}},
		"no posseg state": {{"word", "我", "1 r"}},
	} {
		_, err := NewJieba(func(each func(kind, key, value string) error) error {
			for _, r := range rows {
				if err := each(r[0], r[1], r[2]); err != nil {
					return err
				}
			}
			return nil
		})
		if err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

// Emissions are found by state whatever order their rows come in, and every dictionary word is found, the first in
// byte order too.
func TestJiebaTablesFindEveryEntry(t *testing.T) {
	j, err := NewJieba(jiebaRows([3]string{"word", "一", "3 m"}, [3]string{"posseg-start", "S,v", "-1"},
		[3]string{"posseg-emit", "S,v|x", "-2"}, [3]string{"posseg-emit", "S,r|x", "-3"}))
	if err != nil {
		t.Fatal(err)
	}
	if f, tag := j.lookup([]rune("一")); f != 3 || tag != "m" {
		t.Errorf("lookup(一) = %d, %q", f, tag)
	}
	if f, tag := j.lookup([]rune("我")); f != 1 || tag != "r" {
		t.Errorf("lookup(我) = %d, %q", f, tag)
	}
	for name, want := range map[string]float64{"S,r": -3, "S,v": -2} {
		y := slices.Index(j.pos.names, name)
		if got := j.pos.emit['x'].of(y); got != want {
			t.Errorf("emission of x in %s = %v, want %v", name, got, want)
		}
	}
}

// re_han_default of jieba 0.42.1 takes U+4E00 to U+9FD5.
func TestHanRangeIsJiebas(t *testing.T) {
	for r, want := range map[rune]bool{0x4e00: true, 0x9fd5: true, 0x4dff: false, 0x9fd6: false} {
		if isHanRange(r) != want {
			t.Errorf("isHanRange(%U) = %v", r, !want)
		}
	}
}
