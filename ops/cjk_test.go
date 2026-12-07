package ops

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"
)

// The indexes built from golang.org/x/text are the WHATWG indexes of 2024-09-18
// (https://encoding.spec.whatwg.org/index-big5.txt and the others): the SHA-256 of their lines "<pointer> <code point
// in hex>", by pointer, of every pointer with a code point.
func TestIndexesAreWHATWGs(t *testing.T) {
	for name, c := range map[string]struct {
		index []rune
		sum   string
	}{
		"big5":    {big5Index.get(), "9dc1cd2bca5d54a934541f0941ad206524077446964d8750355b61f83181c0fe"},
		"euc-kr":  {eucKRIndex.get(), "e05304009fa6956bacd721e4328cac6534e1947cbd624837d1f23ce14845e16f"},
		"jis0208": {jis0208Index.get(), "d7d155dd3a24dac9c122d69e9c2b1e64e7bd934d9532fa27675b0f813aac8d21"},
		"jis0212": {jis0212Index.get(), "e11d762d8eb2fbc182cb8f28c914a15e04a2605cea76955fd2b2863180687ce0"},
	} {
		var b strings.Builder
		for p, r := range c.index {
			if r >= 0 {
				fmt.Fprintf(&b, "%d %X\n", p, r)
			}
		}
		sum := sha256.Sum256([]byte(b.String()))
		if got := hex.EncodeToString(sum[:]); got != c.sum {
			t.Errorf("index-%s: sha256 %s, want %s", name, got, c.sum)
		}
	}
}
