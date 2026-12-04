package ops

import (
	"bytes"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/text/encoding/htmlindex"
	"golang.org/x/text/transform"

	"github.com/ZhijieGears/lexical/gen"
)

type codec struct {
	decode func([]byte) string
	encode func(string) ([]byte, int)
}

var codecs = func() map[gen.Encoding]codec {
	m := map[gen.Encoding]codec{
		gen.EncodingGb18030:   {decodeGB18030, func(s string) ([]byte, int) { return encodeGB18030(s, false) }},
		gen.EncodingGbk:       {decodeGB18030, func(s string) ([]byte, int) { return encodeGB18030(s, true) }},
		gen.EncodingBig5:      {decodeBig5, encodeBig5},
		gen.EncodingShiftJis:  {decodeShiftJIS, encodeShiftJIS},
		gen.EncodingEucJp:     {decodeEUCJP, encodeEUCJP},
		gen.EncodingIso2022Jp: {decodeISO2022JP, encodeISO2022JP},
		gen.EncodingEucKr:     {decodeEUCKR, encodeEUCKR},
		gen.EncodingUtf8:      {decodeUTF8, func(s string) ([]byte, int) { return []byte(s), 0 }},
		gen.EncodingUtf16le:   {func(b []byte) string { return decodeUTF16(b, false) }, func(s string) ([]byte, int) { return encodeUTF16(s, false), 0 }},
		gen.EncodingUtf16be:   {func(b []byte) string { return decodeUTF16(b, true) }, func(s string) ([]byte, int) { return encodeUTF16(s, true), 0 }},
	}
	for _, e := range gen.Encoding("").AllValues() {
		if _, ok := m[e]; !ok {
			m[e] = codec{
				func(b []byte) string { return singleByteTable(e).decodeBytes(b) },
				func(s string) ([]byte, int) { return singleByteTable(e).encodeString(s) },
			}
		}
	}
	return m
}()

func Decode(name gen.Encoding, b []byte) gen.DecodeResult {
	text := codecs[name].decode(b)
	return gen.DecodeResult{Text: text, Replacements: strings.Count(text, string(utf8.RuneError))}
}

func Encode(name gen.Encoding, s string) gen.EncodeResult {
	out, bad := codecs[name].encode(s)
	return gen.EncodeResult{Data: out, Unmappable: bad}
}

var utf8Decoder, _ = htmlindex.Get("utf-8")

// The UTF-8 decoder of golang.org/x/text v0.44.0 replaces malformed sequences as the WHATWG Encoding Standard
// (section 8.1.1) does; the standard's decode removes a leading byte order mark.
func decodeUTF8(b []byte) string {
	out, _, err := transform.Bytes(utf8Decoder.NewDecoder(), bytes.TrimPrefix(b, []byte{0xEF, 0xBB, 0xBF}))
	if err != nil {
		panic(err)
	}
	return string(out)
}

func encodeUTF16(s string, bigEndian bool) []byte {
	units := utf16.Encode([]rune(s))
	out := make([]byte, 0, 2*len(units))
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
