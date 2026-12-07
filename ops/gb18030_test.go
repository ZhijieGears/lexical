package ops

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"
)

func sumLines(each func(add func(pointer int, code rune))) string {
	var b strings.Builder
	each(func(p int, r rune) { fmt.Fprintf(&b, "%d %X\n", p, r) })
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:])
}

// The two-byte table and the four-byte ranges are index-gb18030 and index-gb18030-ranges of the WHATWG Encoding
// Standard of 2024-09-18 (https://encoding.spec.whatwg.org/index-gb18030.txt): the SHA-256 of their lines
// "<pointer> <code point in hex>", by pointer.
func TestGB18030TablesAreWHATWGs(t *testing.T) {
	if got := sumLines(func(add func(int, rune)) {
		for p, r := range gbTables.get().decode {
			add(p, r)
		}
	}); got != "3af234429c1c730052b00d43c2231a9f66a5eacf96e8b651279833c632d6b037" {
		t.Errorf("index-gb18030: sha256 %s", got)
	}
	if got := sumLines(func(add func(int, rune)) {
		for _, g := range gbRanges {
			add(int(g.pointer), g.code)
		}
	}); got != "99ac779210c3e3124582040224a828c9eaeb457141c8ae822c711e5594656f08" {
		t.Errorf("index-gb18030-ranges: sha256 %s", got)
	}
}

// The gb18030 and GBK encoders give, for every code point but the surrogates, the bytes of the WHATWG gb18030 encoder of
// 2024-09-18 (section 10.2.2, with its table of 18 code points and both indexes), and ? for one they cannot encode:
// the SHA-256 of the whole output.
func TestGB18030EncoderIsWHATWGs(t *testing.T) {
	var b strings.Builder
	for r := rune(0); r <= 0x10FFFF; r++ {
		if r < 0xD800 || r > 0xDFFF {
			b.WriteRune(r)
		}
	}
	for gbk, want := range map[bool]string{
		false: "43985ab9d7f03980817f227123baaf130f22858b34afb9d60eac2628e2ecf3b4",
		true:  "fbc100e5fe0540093a6c7ee6f3e324e515537d0c42372ba1162c15293f8cb101",
	} {
		out, _ := encodeGB18030(b.String(), gbk)
		sum := sha256.Sum256(out)
		if got := hex.EncodeToString(sum[:]); got != want {
			t.Errorf("GBK %v: sha256 %s, want %s", gbk, got, want)
		}
	}
}

// The gb18030 decoder reads every two- and four-byte sequence as the WHATWG decoder of 2024-09-18 does (section
// 10.2.1, both indexes): the SHA-256 of the decoded text of all of them in a row.
func TestGB18030DecoderIsWHATWGs(t *testing.T) {
	var in []byte
	for lead := 0x81; lead <= 0xFE; lead++ {
		for trail := 0x40; trail <= 0xFE; trail++ {
			if trail != 0x7F {
				in = append(in, byte(lead), byte(trail))
			}
		}
	}
	for b1 := 0x81; b1 <= 0xFE; b1++ {
		for b2 := 0x30; b2 <= 0x39; b2++ {
			for b3 := 0x81; b3 <= 0xFE; b3++ {
				for b4 := 0x30; b4 <= 0x39; b4++ {
					in = append(in, byte(b1), byte(b2), byte(b3), byte(b4))
				}
			}
		}
	}
	sum := sha256.Sum256([]byte(decodeGB18030(in)))
	if got := hex.EncodeToString(sum[:]); got != "37c6a8e7fe7cb79b88ae931de7a108a0edf6436a36a64498e237215fb65621e8" {
		t.Errorf("sha256 %s", got)
	}
}
