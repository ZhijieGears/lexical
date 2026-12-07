package ops

import "testing"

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
