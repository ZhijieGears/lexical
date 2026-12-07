package ops

import (
	"crypto/sha256"
	"encoding/hex"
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
		got := sumLines(func(add func(int, rune)) {
			for p, r := range c.index {
				if r >= 0 {
					add(p, r)
				}
			}
		})
		if got != c.sum {
			t.Errorf("index-%s: sha256 %s, want %s", name, got, c.sum)
		}
	}
}

// The encoders give, for every code point but the surrogates, the bytes of the WHATWG encoders of 2024-09-18 (sections
// 11 to 13, the index pointers of index-big5, index-euc-kr, index-jis0208 and index-iso-2022-jp-katakana as they read
// them), and ? for one they cannot encode: the SHA-256 of the whole output.
func TestEncodersAreWHATWGs(t *testing.T) {
	var b strings.Builder
	for r := rune(0); r <= 0x10FFFF; r++ {
		if r < 0xD800 || r > 0xDFFF {
			b.WriteRune(r)
		}
	}
	all := b.String()
	for name, c := range map[string]struct {
		encode func(string) ([]byte, int)
		sum    string
	}{
		"big5":      {encodeBig5, "9a901d614297d136e15463901006e390159e86b330f8cd798691001e6ac36ee4"},
		"euc-kr":    {encodeEUCKR, "f34d46722a11a65c209815bf37993a4221bd990f7c7bda8adf48f13c5264d3c3"},
		"shift_jis": {encodeShiftJIS, "da77a1e30c53e5634a65ee1ce1596803d23e86d01b2c7f6987b0690d3082d576"},
		"euc-jp":    {encodeEUCJP, "352d8cdaefd5fcc106f0844b2dfb1ca7a1f3c397eae45485ce6dae3c78903ab1"},
		// One string: the encoder switches between ASCII, Roman and JIS X 0208 as the code points need.
		"iso-2022-jp": {encodeISO2022JP, "2c3ad01a57252def8e1748dd48318b67d35e3c23129aa798dce57414c300a0c2"},
	} {
		out, _ := c.encode(all)
		sum := sha256.Sum256(out)
		if got := hex.EncodeToString(sum[:]); got != c.sum {
			t.Errorf("%s: sha256 %s, want %s", name, got, c.sum)
		}
	}
}
