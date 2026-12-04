package ops

import (
	"testing"

	"github.com/ZhijieGears/lexical/gen"
)

func TestEveryEncodingOfTheContract(t *testing.T) {
	for _, e := range gen.Encoding("").AllValues() {
		text := "Az09 ~"
		r := Encode(e, text)
		if r.Unmappable != 0 {
			t.Errorf("%s cannot encode %q", e, text)
		}
		if got := Decode(e, r.Data); got.Text != text {
			t.Errorf("%s: %q decodes to %q", e, r.Data, got.Text)
		}
	}
}
