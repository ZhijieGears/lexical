package ops

import (
	"bytes"
	"sync"
	"unicode/utf8"

	"golang.org/x/text/encoding/htmlindex"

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
func singleByteTable(name gen.Encoding) *singleByte {
	if t, ok := singleByteTables.Load(name); ok {
		if t, ok := t.(*singleByte); ok {
			return t
		}
	}
	e, err := htmlindex.Get(string(name))
	if err != nil {
		panic(err)
	}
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
	out := make([]byte, 0, len(b)*2)
	for _, c := range b {
		if c < 0x80 {
			out = append(out, c)
		} else {
			out = utf8.AppendRune(out, t.decode[c-0x80])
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
	out := make([]byte, 0, len(b)*3/2)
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
		case u >= 0xDC00 && u <= 0xDFFF:
			out = utf8.AppendRune(out, utf8.RuneError)
		default:
			out = utf8.AppendRune(out, u)
		}
	}
	if i < len(b) {
		out = utf8.AppendRune(out, utf8.RuneError)
	}
	return string(out)
}
