package ops

import (
	"bytes"
	"fmt"
	"slices"
	"sync"
	"unicode/utf8"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"

	"github.com/ZhijieGears/lexical/gen"
)

type singleByte struct {
	decode [128]rune
	encode map[rune]byte
}

var singleByteTables sync.Map

// golang.org/x/text v0.44.0 decodes the bytes 0x80 to 0x9F that a code page leaves undefined to U+FFFD; the
// single-byte indexes of the WHATWG Encoding Standard map them to the C1 control of the same value and agree with
// x/text everywhere else.
// singleByteEncoding gives the golang.org/x/text v0.44.0 code page of each single-byte encoding of the contract,
// the ones its encoding/htmlindex gives for the WHATWG names.
func singleByteEncoding(name gen.Encoding) encoding.Encoding {
	switch name { //nolint:exhaustive // the multi-byte encodings are multiByteCodec's
	case gen.EncodingIbm866:
		return charmap.CodePage866
	case gen.EncodingIso88592:
		return charmap.ISO8859_2
	case gen.EncodingIso88593:
		return charmap.ISO8859_3
	case gen.EncodingIso88594:
		return charmap.ISO8859_4
	case gen.EncodingIso88595:
		return charmap.ISO8859_5
	case gen.EncodingIso88596:
		return charmap.ISO8859_6
	case gen.EncodingIso88597:
		return charmap.ISO8859_7
	case gen.EncodingIso88598:
		return charmap.ISO8859_8
	case gen.EncodingIso885910:
		return charmap.ISO8859_10
	case gen.EncodingIso885913:
		return charmap.ISO8859_13
	case gen.EncodingIso885914:
		return charmap.ISO8859_14
	case gen.EncodingIso885915:
		return charmap.ISO8859_15
	case gen.EncodingIso885916:
		return charmap.ISO8859_16
	case gen.EncodingKoi8R:
		return charmap.KOI8R
	case gen.EncodingKoi8U:
		return charmap.KOI8U
	case gen.EncodingMacintosh:
		return charmap.Macintosh
	case gen.EncodingWindows874:
		return charmap.Windows874
	case gen.EncodingWindows1250:
		return charmap.Windows1250
	case gen.EncodingWindows1251:
		return charmap.Windows1251
	case gen.EncodingWindows1252:
		return charmap.Windows1252
	case gen.EncodingWindows1253:
		return charmap.Windows1253
	case gen.EncodingWindows1254:
		return charmap.Windows1254
	case gen.EncodingWindows1255:
		return charmap.Windows1255
	case gen.EncodingWindows1256:
		return charmap.Windows1256
	case gen.EncodingWindows1257:
		return charmap.Windows1257
	case gen.EncodingWindows1258:
		return charmap.Windows1258
	case gen.EncodingXMACCyrillic:
		return charmap.MacintoshCyrillic
	}
	panic(fmt.Sprintf("not a single-byte encoding: %s", name))
}

func singleByteEncodings() []gen.Encoding {
	return slices.DeleteFunc(gen.Encoding("").AllValues(), func(e gen.Encoding) bool {
		_, ok := multiByteCodec(e)
		return ok
	})
}

func singleByteTable(name gen.Encoding) *singleByte {
	if t, ok := singleByteTables.Load(name); ok {
		if t, ok := t.(*singleByte); ok {
			return t
		}
	}
	e := singleByteEncoding(name)
	t := &singleByte{encode: map[rune]byte{}}
	d := e.NewDecoder()
	buf := make([]byte, 4)
	for i := range t.decode {
		b := byte(0x80 + i)
		n, _, _ := d.Transform(buf, []byte{b}, true)
		r, _ := utf8.DecodeRune(buf[:n])
		if r == utf8.RuneError && b <= 0x9F {
			r = rune(b)
		}
		t.decode[i] = r
		if r != utf8.RuneError {
			if _, dup := t.encode[r]; !dup {
				t.encode[r] = b
			}
		}
	}
	singleByteTables.Store(name, t)
	return t
}

func (t *singleByte) decodeBytes(b []byte) string {
	out := make([]byte, 0, len(b)*2) // equivalent mutant: ARITHMETIC_BASE: only the capacity
	for _, c := range b {
		if c < 0x80 {
			out = append(out, c)
		} else {
			out = utf8.AppendRune(out, t.decode[c-0x80]) // equivalent mutant: ARITHMETIC_BASE, INVERT_NEGATIVES: c+0x80 is the same byte
		}
	}
	return string(out)
}

func (t *singleByte) encodeString(s string) ([]byte, int) {
	out := make([]byte, 0, len(s))
	bad := 0
	for _, r := range s {
		switch b, ok := t.encode[r]; {
		case r < 0x80:
			out = append(out, low(int(r)))
		case ok:
			out = append(out, b)
		default:
			out = append(out, '?')
			bad++
		}
	}
	return out, bad
}

// The UTF-16LE and UTF-16BE decoders of the WHATWG Encoding Standard, section 14.2.1: an unpaired surrogate is one
// error, and a byte or surrogate left over at the end is one error together.
func decodeUTF16(b []byte, bigEndian bool) string {
	if bigEndian {
		b = bytes.TrimPrefix(b, []byte{0xFE, 0xFF})
	} else {
		b = bytes.TrimPrefix(b, []byte{0xFF, 0xFE})
	}
	out := make([]byte, 0, len(b)*3/2) // equivalent mutant: ARITHMETIC_BASE: only the capacity
	unit := func(i int) rune {
		if bigEndian {
			return rune(b[i])<<8 | rune(b[i+1])
		}
		return rune(b[i+1])<<8 | rune(b[i])
	}
	i := 0
	for ; i+1 < len(b); i += 2 {
		u := unit(i)
		switch {
		case u >= 0xD800 && u <= 0xDBFF:
			if i+3 < len(b) {
				if v := unit(i + 2); v >= 0xDC00 && v <= 0xDFFF {
					out = utf8.AppendRune(out, 0x10000+(u-0xD800)<<10+(v-0xDC00))
					i += 2
					continue
				}
				out = utf8.AppendRune(out, utf8.RuneError)
				continue
			}
			out = utf8.AppendRune(out, utf8.RuneError)
			return string(out)
		default:
			// Go 1.27's utf8.AppendRune writes U+FFFD for any surrogate, so a trail without its lead is one error.
			out = utf8.AppendRune(out, u)
		}
	}
	if i < len(b) {
		out = utf8.AppendRune(out, utf8.RuneError)
	}
	return string(out)
}
