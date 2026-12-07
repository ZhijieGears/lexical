package ops

import (
	"bytes"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	xunicode "golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"

	"github.com/ZhijieGears/lexical/gen"
)

type codec struct {
	decode func([]byte) string
	encode func(string) ([]byte, int)
}

func codecOf(name gen.Encoding) codec {
	if c, ok := multiByteCodec(name); ok {
		return c
	}
	return codec{
		func(b []byte) string { return singleByteTable(name).decodeBytes(b) },
		func(s string) ([]byte, int) { return singleByteTable(name).encodeString(s) },
	}
}

func multiByteCodec(name gen.Encoding) (codec, bool) {
	switch name { //nolint:exhaustive // the single-byte encodings are singleByteTable's
	case gen.EncodingGb18030:
		return codec{decodeGB18030, func(s string) ([]byte, int) { return encodeGB18030(s, false) }}, true
	case gen.EncodingGbk:
		return codec{decodeGB18030, func(s string) ([]byte, int) { return encodeGB18030(s, true) }}, true
	case gen.EncodingBig5:
		return codec{decodeBig5, encodeBig5}, true
	case gen.EncodingShiftJis:
		return codec{decodeShiftJIS, encodeShiftJIS}, true
	case gen.EncodingEucJp:
		return codec{decodeEUCJP, encodeEUCJP}, true
	case gen.EncodingIso2022Jp:
		return codec{decodeISO2022JP, encodeISO2022JP}, true
	case gen.EncodingEucKr:
		return codec{decodeEUCKR, encodeEUCKR}, true
	case gen.EncodingUtf8:
		return codec{decodeUTF8, func(s string) ([]byte, int) { return []byte(s), 0 }}, true
	case gen.EncodingUtf16le:
		return codec{func(b []byte) string { return decodeUTF16(b, false) }, func(s string) ([]byte, int) { return encodeUTF16(s, false), 0 }}, true
	case gen.EncodingUtf16be:
		return codec{func(b []byte) string { return decodeUTF16(b, true) }, func(s string) ([]byte, int) { return encodeUTF16(s, true), 0 }}, true
	}
	return codec{}, false
}

func Decode(name gen.Encoding, b []byte) gen.DecodeResult {
	text := codecOf(name).decode(b)
	return gen.DecodeResult{Text: text, Replacements: strings.Count(text, string(utf8.RuneError))}
}

func Encode(name gen.Encoding, s string) gen.EncodeResult {
	out, bad := codecOf(name).encode(s)
	return gen.EncodeResult{Data: out, Unmappable: bad}
}

// The UTF-8 decoder of golang.org/x/text v0.44.0 replaces malformed sequences as the WHATWG Encoding Standard
// (section 8.1.1) does; the standard's decode removes a leading byte order mark.
func decodeUTF8(b []byte) string {
	out, _, err := transform.Bytes(xunicode.UTF8.NewDecoder(), bytes.TrimPrefix(b, []byte{0xEF, 0xBB, 0xBF}))
	if err != nil {
		panic(err)
	}
	return string(out)
}

func encodeUTF16(s string, bigEndian bool) []byte {
	units := utf16.Encode([]rune(s))
	out := make([]byte, 0, 2*len(units)) // equivalent mutant: ARITHMETIC_BASE: only the capacity
	for _, u := range units {
		if bigEndian {
			out = append(out, byte(u>>8), byte(u&0xFF))
		} else {
			out = append(out, byte(u&0xFF), byte(u>>8))
		}
	}
	return out
}

func low(v int) byte { return byte(v & 0xFF) }
