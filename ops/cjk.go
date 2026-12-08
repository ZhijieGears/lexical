package ops

import (
	"unicode/utf8"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/korean"
	"golang.org/x/text/encoding/traditionalchinese"
)

// The decoders below follow the WHATWG Encoding Standard (sections 11 to 13), including where a failed sequence
// resumes. Their indexes come from the golang.org/x/text v0.44.0 decoders, which agree with the WHATWG indexes
// (index-big5, index-jis0208, index-jis0212, index-euc-kr, 2024-09-18) at every pointer; x/text's own decoders
// differ in error handling, the Shift_JIS user-defined area and the ISO-2022-JP Roman and shift bytes.

func pairIndex(e encoding.Encoding, n int, bytesOf func(p int) []byte) []rune {
	t := make([]rune, n)
	d := e.NewDecoder()
	buf := make([]byte, 16)
	for p := range t {
		t[p] = -1
		b := bytesOf(p)
		if b == nil {
			continue
		}
		k, _, err := d.Transform(buf, b, true)
		if err != nil {
			continue
		}
		if r, size := utf8.DecodeRune(buf[:k]); r != utf8.RuneError && size == k {
			t[p] = r
		}
	}
	return t
}

var big5Index = lazy[[]rune]{build: func() []rune {
	return pairIndex(traditionalchinese.Big5, 126*157, func(p int) []byte {
		trail := low(p % 157)
		if trail < 0x3F {
			trail += 0x40
		} else {
			trail += 0x62
		}
		return []byte{low(p/157 + 0x81), trail}
	})
}}

var eucKRIndex = lazy[[]rune]{build: func() []rune {
	return pairIndex(korean.EUCKR, 126*190, func(p int) []byte {
		return []byte{low(p/190 + 0x81), low(p%190 + 0x41)}
	})
}}

var jis0208Index = lazy[[]rune]{build: func() []rune {
	return pairIndex(japanese.ShiftJIS, 60*188, func(p int) []byte {
		if p >= 8836 && p <= 10715 { // equivalent mutant: CONDITIONALS_BOUNDARY: x/text has no code point at the user-defined pointers
			return nil
		}
		lead, trail := low(p/188), low(p%188)
		if lead < 0x1F {
			lead += 0x81
		} else {
			lead += 0xC1
		}
		if trail < 0x3F {
			trail += 0x40
		} else {
			trail += 0x41
		}
		return []byte{lead, trail}
	})
}}

var jis0212Index = lazy[[]rune]{build: func() []rune {
	return pairIndex(japanese.EUCJP, 94*94, func(p int) []byte {
		return []byte{0x8F, low(p/94 + 0xA1), low(p%94 + 0xA1)}
	})
}}

type decodeBuf struct {
	out []byte
}

func (d *decodeBuf) put(r rune) { d.out = utf8.AppendRune(d.out, r) }
func (d *decodeBuf) bad()       { d.out = utf8.AppendRune(d.out, utf8.RuneError) }

func twoByte(b []byte, single func(c byte) (rune, bool), isLead func(c byte) bool, pair func(lead, c byte, d *decodeBuf) bool) string {
	d := decodeBuf{out: make([]byte, 0, len(b)*2)} // equivalent mutant: ARITHMETIC_BASE: only the capacity
	for i := 0; i < len(b); i++ {
		c := b[i]
		if r, ok := single(c); ok {
			d.put(r)
			continue
		}
		if !isLead(c) {
			d.bad()
			continue
		}
		if i+1 >= len(b) {
			d.bad()
			break
		}
		i++
		if !pair(c, b[i], &d) {
			d.bad()
			if b[i] < 0x80 {
				i--
			}
		}
	}
	return string(d.out)
}

func decodeBig5(b []byte) string {
	t := big5Index.get()
	return twoByte(b,
		func(c byte) (rune, bool) { return rune(c), c < 0x80 },
		func(c byte) bool { return c >= 0x81 && c <= 0xFE },
		func(lead, c byte, d *decodeBuf) bool {
			offset := 0x40
			if c >= 0x7F { // equivalent mutant: CONDITIONALS_BOUNDARY: 0x7F is no trail byte, refused below
				offset = 0x62
			}
			if (c < 0x40 || c > 0x7E) && (c < 0xA1 || c > 0xFE) {
				return false
			}
			p := (int(lead)-0x81)*157 + int(c) - offset
			switch p {
			case 1133:
				d.put(0xCA)
				d.put(0x304)
				return true
			case 1135:
				d.put(0xCA)
				d.put(0x30C)
				return true
			case 1164:
				d.put(0xEA)
				d.put(0x304)
				return true
			case 1166:
				d.put(0xEA)
				d.put(0x30C)
				return true
			}
			if r := t[p]; r >= 0 { // equivalent mutant: CONDITIONALS_BOUNDARY: no index maps a pointer to U+0000
				d.put(r)
				return true
			}
			return false
		})
}

func decodeEUCKR(b []byte) string {
	t := eucKRIndex.get()
	return twoByte(b,
		func(c byte) (rune, bool) { return rune(c), c < 0x80 },
		func(c byte) bool { return c >= 0x81 && c <= 0xFE },
		func(lead, c byte, d *decodeBuf) bool {
			if c < 0x41 || c > 0xFE {
				return false
			}
			if r := t[(int(lead)-0x81)*190+int(c)-0x41]; r >= 0 { // equivalent mutant: CONDITIONALS_BOUNDARY: no index maps a pointer to U+0000
				d.put(r)
				return true
			}
			return false
		})
}

func decodeShiftJIS(b []byte) string {
	t := jis0208Index.get()
	return twoByte(b,
		func(c byte) (rune, bool) {
			switch {
			case c <= 0x80:
				return rune(c), true
			case c >= 0xA1 && c <= 0xDF:
				return 0xFF61 - 0xA1 + rune(c), true
			}
			return 0, false
		},
		func(c byte) bool { return c >= 0x81 && c <= 0x9F || c >= 0xE0 && c <= 0xFC },
		func(lead, c byte, d *decodeBuf) bool {
			offset, leadOffset := 0x40, 0x81
			if c >= 0x7F { // equivalent mutant: CONDITIONALS_BOUNDARY: 0x7F is no trail byte, refused below
				offset = 0x41
			}
			if lead >= 0xA0 { // equivalent mutant: CONDITIONALS_BOUNDARY: 0xA0 is no lead byte
				leadOffset = 0xC1
			}
			if (c < 0x40 || c > 0x7E) && (c < 0x80 || c > 0xFC) {
				return false
			}
			p := (int(lead)-leadOffset)*188 + int(c) - offset
			if p >= 8836 && p <= 10715 {
				d.put(0xE000 - 8836 + rune(p))
				return true
			}
			if r := t[p]; r >= 0 { // equivalent mutant: CONDITIONALS_BOUNDARY: no index maps a pointer to U+0000
				d.put(r)
				return true
			}
			return false
		})
}

func decodeEUCJP(b []byte) string {
	t0208, t0212 := jis0208Index.get(), jis0212Index.get()
	d := decodeBuf{out: make([]byte, 0, len(b)*2)} // equivalent mutant: ARITHMETIC_BASE: only the capacity
	for i := 0; i < len(b); i++ {
		c := b[i]
		switch {
		case c < 0x80:
			d.put(rune(c))
			continue
		case c != 0x8E && c != 0x8F && (c < 0xA1 || c > 0xFE):
			d.bad()
			continue
		case i+1 >= len(b):
			d.bad()
			return string(d.out)
		}
		lead, c2 := c, b[i+1]
		i++
		switch {
		case lead == 0x8E && c2 >= 0xA1 && c2 <= 0xDF:
			d.put(0xFF61 - 0xA1 + rune(c2))
			continue
		case lead == 0x8F && c2 >= 0xA1 && c2 <= 0xFE:
			if i+1 >= len(b) {
				d.bad()
				return string(d.out)
			}
			i++
			if c3 := b[i]; c3 >= 0xA1 && c3 <= 0xFE {
				if r := t0212[(int(c2)-0xA1)*94+int(c3)-0xA1]; r >= 0 { // equivalent mutant: CONDITIONALS_BOUNDARY: no index maps a pointer to U+0000
					d.put(r)
					continue
				}
			}
			d.bad()
			if b[i] < 0x80 {
				i--
			}
			continue
		}
		if lead >= 0xA1 && c2 >= 0xA1 && c2 <= 0xFE {
			if r := t0208[(int(lead)-0xA1)*94+int(c2)-0xA1]; r >= 0 { // equivalent mutant: CONDITIONALS_BOUNDARY: no index maps a pointer to U+0000
				d.put(r)
				continue
			}
		}
		d.bad()
		if c2 < 0x80 {
			i--
		}
	}
	return string(d.out)
}

type iso2022State uint8

const (
	isoASCII iso2022State = iota
	isoRoman
	isoKatakana
	isoLead
	isoTrail
	isoEscapeStart
	isoEscape
)

func decodeISO2022JP(b []byte) string {
	t := jis0208Index.get()
	d := decodeBuf{out: make([]byte, 0, len(b)*2)} // equivalent mutant: ARITHMETIC_BASE: only the capacity
	state, outState := isoASCII, isoASCII
	var lead byte
	output := false
	for i := 0; i <= len(b); i++ {
		eof := i == len(b)
		var c byte
		if !eof {
			c = b[i]
		}
		switch state {
		case isoASCII, isoRoman, isoKatakana, isoLead:
			switch {
			case eof:
				return string(d.out)
			case c == 0x1B:
				state = isoEscapeStart
				continue
			}
			output = false
			switch {
			case state == isoASCII && c <= 0x7F && c != 0x0E && c != 0x0F:
				d.put(rune(c))
			case state == isoRoman && c == 0x5C:
				d.put(0xA5)
			case state == isoRoman && c == 0x7E:
				d.put(0x203E)
			case state == isoRoman && c <= 0x7F && c != 0x0E && c != 0x0F:
				d.put(rune(c))
			case state == isoKatakana && c >= 0x21 && c <= 0x5F:
				d.put(0xFF61 - 0x21 + rune(c))
			case state == isoLead && c >= 0x21 && c <= 0x7E:
				lead, state = c, isoTrail
			default:
				d.bad()
			}
		case isoTrail:
			switch {
			case eof:
				d.bad()
				return string(d.out)
			case c == 0x1B:
				state = isoEscapeStart
				d.bad()
			case c >= 0x21 && c <= 0x7E:
				state = isoLead
				if r := t[(int(lead)-0x21)*94+int(c)-0x21]; r >= 0 { // equivalent mutant: CONDITIONALS_BOUNDARY: no index maps a pointer to U+0000
					d.put(r)
				} else {
					d.bad()
				}
			default:
				state = isoLead
				d.bad()
			}
		case isoEscapeStart:
			// equivalent mutant: INVERT_LOGICAL: another byte fails in the escape state and is read again, as here
			if !eof && (c == 0x24 || c == 0x28) {
				lead, state = c, isoEscape
				continue
			}
			output, state = false, outState
			d.bad()
			i--
		case isoEscape:
			next, ok := isoASCII, true
			switch {
			case eof:
				ok = false
			case lead == 0x28 && c == 0x42:
				next = isoASCII
			case lead == 0x28 && c == 0x4A:
				next = isoRoman
			case lead == 0x28 && c == 0x49:
				next = isoKatakana
			case lead == 0x24 && (c == 0x40 || c == 0x42):
				next = isoLead
			default:
				ok = false
			}
			if ok {
				state, outState = next, next
				if output {
					d.bad()
				}
				output = true
				continue
			}
			output, state = false, outState
			d.bad()
			i -= 2
		}
	}
	return string(d.out)
}

type pointerOf struct {
	bmp   [0x10000]uint16
	other map[rune]int
}

func (m *pointerOf) set(r rune, p int) {
	if r < 0x10000 { // equivalent mutant: CONDITIONALS_BOUNDARY: no index has U+10000
		m.bmp[r] = uint16((p + 1) & 0xFFFF)
	} else {
		m.other[r] = p
	}
}

func (m *pointerOf) get(r rune) (int, bool) {
	if r < 0x10000 {
		p := int(m.bmp[r])
		return p - 1, p != 0
	}
	p, ok := m.other[r]
	return p, ok
}

func reverse(t []rune, from int, skip func(p int) bool) *pointerOf {
	m := &pointerOf{other: map[rune]int{}}
	for p := len(t) - 1; p >= from; p-- {
		if t[p] >= 0 && (skip == nil || !skip(p)) { // equivalent mutant: CONDITIONALS_BOUNDARY: no index has U+0000
			m.set(t[p], p)
		}
	}
	return m
}

// The Big5 encoder of the WHATWG Encoding Standard, section 11.1.2: no HKSCS pointers below (0xA1 - 0x81) * 157,
// and the last pointer for six code points that the index lists twice.
var big5Encode = lazy[*pointerOf]{build: func() *pointerOf {
	t := big5Index.get()
	m := reverse(t, (0xA1-0x81)*157, nil)
	for _, r := range []rune{0x2550, 0x255E, 0x2561, 0x256A, 0x5341, 0x5345} {
		for p := len(t) - 1; p >= 0; p-- { // equivalent mutant: CONDITIONALS_BOUNDARY: index-big5 has nothing at 0
			if t[p] == r {
				m.set(r, p)
				break
			}
		}
	}
	return m
}}

var eucKREncode = lazy[*pointerOf]{build: func() *pointerOf { return reverse(eucKRIndex.get(), 0, nil) }}

// Section 12.3.2: index Shift_JIS pointer leaves out the pointers 8272 to 8835.
var shiftJISEncode = lazy[*pointerOf]{build: func() *pointerOf {
	// equivalent mutant: CONDITIONALS_BOUNDARY: index-jis0208 has nothing at 8272 or 8835
	return reverse(jis0208Index.get(), 0, func(p int) bool { return p >= 8272 && p <= 8835 })
}}

var jis0208Encode = lazy[*pointerOf]{build: func() *pointerOf { return reverse(jis0208Index.get(), 0, nil) }}

type encodeBuf struct {
	out []byte
	bad int
}

func (e *encodeBuf) unmappable() {
	e.out = append(e.out, '?')
	e.bad++
}

func encodeBig5(s string) ([]byte, int) {
	m := big5Encode.get()
	e := encodeBuf{out: make([]byte, 0, len(s))}
	for _, r := range s {
		if r < 0x80 {
			e.out = append(e.out, low(int(r)))
			continue
		}
		p, ok := m.get(r)
		if !ok {
			e.unmappable()
			continue
		}
		trail := low(p % 157)
		if trail < 0x3F {
			trail += 0x40
		} else {
			trail += 0x62
		}
		e.out = append(e.out, low(p/157+0x81), trail)
	}
	return e.out, e.bad
}

func encodeEUCKR(s string) ([]byte, int) {
	m := eucKREncode.get()
	e := encodeBuf{out: make([]byte, 0, len(s))}
	for _, r := range s {
		if r < 0x80 {
			e.out = append(e.out, low(int(r)))
			continue
		}
		if p, ok := m.get(r); ok {
			e.out = append(e.out, low(p/190+0x81), low(p%190+0x41))
		} else {
			e.unmappable()
		}
	}
	return e.out, e.bad
}

// Sections 12.1.2 and 12.3.2: U+00A5 and U+203E become the bytes of their JIS X 0201 Roman positions, and U+2212
// is encoded as U+FF0D.
func jisCommon(r rune) (rune, byte, bool) {
	switch r {
	case 0xA5:
		return r, 0x5C, true
	case 0x203E:
		return r, 0x7E, true
	case 0x2212:
		return 0xFF0D, 0, false
	}
	return r, 0, false
}

func encodeShiftJIS(s string) ([]byte, int) {
	m := shiftJISEncode.get()
	e := encodeBuf{out: make([]byte, 0, len(s))}
	for _, r := range s {
		r, b, single := jisCommon(r)
		switch {
		case single:
			e.out = append(e.out, b)
			continue
		case r <= 0x80:
			e.out = append(e.out, low(int(r)))
			continue
		case r >= 0xFF61 && r <= 0xFF9F:
			e.out = append(e.out, byte(r-0xFF61+0xA1))
			continue
		}
		p, ok := m.get(r)
		if !ok {
			e.unmappable()
			continue
		}
		lead, trail := low(p/188), low(p%188)
		if lead < 0x1F {
			lead += 0x81
		} else {
			lead += 0xC1
		}
		if trail < 0x3F {
			trail += 0x40
		} else {
			trail += 0x41
		}
		e.out = append(e.out, lead, trail)
	}
	return e.out, e.bad
}

func encodeEUCJP(s string) ([]byte, int) {
	m := jis0208Encode.get()
	e := encodeBuf{out: make([]byte, 0, len(s))}
	for _, r := range s {
		r, b, single := jisCommon(r)
		switch {
		case single:
			e.out = append(e.out, b)
			continue
		case r < 0x80:
			e.out = append(e.out, low(int(r)))
			continue
		case r >= 0xFF61 && r <= 0xFF9F:
			e.out = append(e.out, 0x8E, byte(r-0xFF61+0xA1))
			continue
		}
		if p, ok := m.get(r); ok {
			e.out = append(e.out, low(p/94+0xA1), low(p%94+0xA1))
		} else {
			e.unmappable()
		}
	}
	return e.out, e.bad
}

// index-iso-2022-jp-katakana of the WHATWG Encoding Standard (2024-09-18): U+FF61 to U+FF9F.
var isoKatakanaIndex = lazy[[]rune]{build: func() []rune {
	return []rune("。「」、・ヲァィゥェォャュョッー" +
		"アイウエオカキクケコサシスセソタ" +
		"チツテトナニヌネノハヒフヘホマミ" +
		"ムメモヤユヨラリルレロワン゛゜")
}}

var isoEscapes = [...][]byte{isoASCII: {0x1B, 0x28, 0x42}, isoRoman: {0x1B, 0x28, 0x4A}, isoLead: {0x1B, 0x24, 0x42}}

// The ISO-2022-JP encoder of the WHATWG Encoding Standard, section 12.2.2; an unmappable character becomes "?" in
// the ASCII state.
func encodeISO2022JP(s string) ([]byte, int) {
	m := jis0208Encode.get()
	e := encodeBuf{out: make([]byte, 0, len(s)+8)}
	state := isoASCII
	to := func(next iso2022State) {
		if state == next {
			return
		}
		state = next
		e.out = append(e.out, isoEscapes[next]...)
	}
	for _, r := range s {
		switch {
		case r == 0x0E || r == 0x0F || r == 0x1B:
			to(isoASCII)
			e.unmappable()
			continue
		case r < 0x80 && state == isoRoman && r != 0x5C && r != 0x7E:
			e.out = append(e.out, low(int(r)))
			continue
		case r < 0x80:
			to(isoASCII)
			e.out = append(e.out, low(int(r)))
			continue
		case r == 0xA5 || r == 0x203E:
			to(isoRoman)
			_, b, _ := jisCommon(r)
			e.out = append(e.out, b)
			continue
		case r == 0x2212:
			r = 0xFF0D
		case r >= 0xFF61 && r <= 0xFF9F:
			r = isoKatakanaIndex.get()[r-0xFF61]
		}
		p, ok := m.get(r)
		if !ok {
			to(isoASCII)
			e.unmappable()
			continue
		}
		to(isoLead)
		e.out = append(e.out, low(p/94+0x21), low(p%94+0x21))
	}
	to(isoASCII)
	return e.out, e.bad
}
