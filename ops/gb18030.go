package ops

import (
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
)

type privateUseKind uint8

const (
	// GBK (code page 936) had a Private Use code point here; GB 18030-2000 or -2005 assigned the standard one.
	assigned privateUseKind = iota
	// GB 18030-2005 still had the Private Use code point; GB 18030-2022 swapped it for the standard one.
	swapped2022
	// GB 18030-2022 keeps the Private Use code point; the standard character has its own four-byte code.
	kept
)

// The two-byte codes of GB 18030 that legacy mappings decoded to the Private Use Area: GB 18030-2022 and
// https://en.wikipedia.org/wiki/GB_18030 (PUA table); the standard code points agree with index-gb18030 of the
// WHATWG Encoding Standard (2024-09-18).
var gbPrivateUse = []struct {
	code     uint16
	pua, std rune
	kind     privateUseKind
}{
	{0xA2E3, 0xE76C, 0x20AC, assigned},
	{0xA6D9, 0xE78D, 0xFE10, swapped2022},
	{0xA6DA, 0xE78E, 0xFE12, swapped2022},
	{0xA6DB, 0xE78F, 0xFE11, swapped2022},
	{0xA6DC, 0xE790, 0xFE13, swapped2022},
	{0xA6DD, 0xE791, 0xFE14, swapped2022},
	{0xA6DE, 0xE792, 0xFE15, swapped2022},
	{0xA6DF, 0xE793, 0xFE16, swapped2022},
	{0xA6EC, 0xE794, 0xFE17, swapped2022},
	{0xA6ED, 0xE795, 0xFE18, swapped2022},
	{0xA6F3, 0xE796, 0xFE19, swapped2022},
	{0xA8BC, 0xE7C7, 0x1E3F, assigned},
	{0xA8BF, 0xE7C8, 0x01F9, assigned},
	{0xA989, 0xE7E7, 0x303E, assigned},
	{0xA98A, 0xE7E8, 0x2FF0, assigned},
	{0xA98B, 0xE7E9, 0x2FF1, assigned},
	{0xA98C, 0xE7EA, 0x2FF2, assigned},
	{0xA98D, 0xE7EB, 0x2FF3, assigned},
	{0xA98E, 0xE7EC, 0x2FF4, assigned},
	{0xA98F, 0xE7ED, 0x2FF5, assigned},
	{0xA990, 0xE7EE, 0x2FF6, assigned},
	{0xA991, 0xE7EF, 0x2FF7, assigned},
	{0xA992, 0xE7F0, 0x2FF8, assigned},
	{0xA993, 0xE7F1, 0x2FF9, assigned},
	{0xA994, 0xE7F2, 0x2FFA, assigned},
	{0xA995, 0xE7F3, 0x2FFB, assigned},
	{0xFE50, 0xE815, 0x2E81, assigned},
	{0xFE51, 0xE816, 0x20087, kept},
	{0xFE52, 0xE817, 0x20089, kept},
	{0xFE53, 0xE818, 0x200CC, kept},
	{0xFE54, 0xE819, 0x2E84, assigned},
	{0xFE55, 0xE81A, 0x3473, assigned},
	{0xFE56, 0xE81B, 0x3447, assigned},
	{0xFE57, 0xE81C, 0x2E88, assigned},
	{0xFE58, 0xE81D, 0x2E8B, assigned},
	{0xFE59, 0xE81E, 0x9FB4, swapped2022},
	{0xFE5A, 0xE81F, 0x359E, assigned},
	{0xFE5B, 0xE820, 0x361A, assigned},
	{0xFE5C, 0xE821, 0x360E, assigned},
	{0xFE5D, 0xE822, 0x2E8C, assigned},
	{0xFE5E, 0xE823, 0x2E97, assigned},
	{0xFE5F, 0xE824, 0x396E, assigned},
	{0xFE60, 0xE825, 0x3918, assigned},
	{0xFE61, 0xE826, 0x9FB5, swapped2022},
	{0xFE62, 0xE827, 0x39CF, assigned},
	{0xFE63, 0xE828, 0x39DF, assigned},
	{0xFE64, 0xE829, 0x3A73, assigned},
	{0xFE65, 0xE82A, 0x39D0, assigned},
	{0xFE66, 0xE82B, 0x9FB6, swapped2022},
	{0xFE67, 0xE82C, 0x9FB7, swapped2022},
	{0xFE68, 0xE82D, 0x3B4E, assigned},
	{0xFE69, 0xE82E, 0x3C6E, assigned},
	{0xFE6A, 0xE82F, 0x3CE0, assigned},
	{0xFE6B, 0xE830, 0x2EA7, assigned},
	{0xFE6C, 0xE831, 0x215D7, kept},
	{0xFE6D, 0xE832, 0x9FB8, swapped2022},
	{0xFE6E, 0xE833, 0x2EAA, assigned},
	{0xFE6F, 0xE834, 0x4056, assigned},
	{0xFE70, 0xE835, 0x415F, assigned},
	{0xFE71, 0xE836, 0x2EAE, assigned},
	{0xFE72, 0xE837, 0x4337, assigned},
	{0xFE73, 0xE838, 0x2EB3, assigned},
	{0xFE74, 0xE839, 0x2EB6, assigned},
	{0xFE75, 0xE83A, 0x2EB7, assigned},
	{0xFE76, 0xE83B, 0x2298F, kept},
	{0xFE77, 0xE83C, 0x43B1, assigned},
	{0xFE78, 0xE83D, 0x43AC, assigned},
	{0xFE79, 0xE83E, 0x2EBB, assigned},
	{0xFE7A, 0xE83F, 0x43DD, assigned},
	{0xFE7B, 0xE840, 0x44D6, assigned},
	{0xFE7C, 0xE841, 0x4661, assigned},
	{0xFE7D, 0xE842, 0x464C, assigned},
	{0xFE7E, 0xE843, 0x9FB9, swapped2022},
	{0xFE80, 0xE844, 0x4723, assigned},
	{0xFE81, 0xE845, 0x4729, assigned},
	{0xFE82, 0xE846, 0x477C, assigned},
	{0xFE83, 0xE847, 0x478D, assigned},
	{0xFE84, 0xE848, 0x2ECA, assigned},
	{0xFE85, 0xE849, 0x4947, assigned},
	{0xFE86, 0xE84A, 0x497A, assigned},
	{0xFE87, 0xE84B, 0x497D, assigned},
	{0xFE88, 0xE84C, 0x4982, assigned},
	{0xFE89, 0xE84D, 0x4983, assigned},
	{0xFE8A, 0xE84E, 0x4985, assigned},
	{0xFE8B, 0xE84F, 0x4986, assigned},
	{0xFE8C, 0xE850, 0x499F, assigned},
	{0xFE8D, 0xE851, 0x499B, assigned},
	{0xFE8E, 0xE852, 0x49B7, assigned},
	{0xFE8F, 0xE853, 0x49B6, assigned},
	{0xFE90, 0xE854, 0x9FBA, swapped2022},
	{0xFE91, 0xE855, 0x241FE, kept},
	{0xFE92, 0xE856, 0x4CA3, assigned},
	{0xFE93, 0xE857, 0x4C9F, assigned},
	{0xFE94, 0xE858, 0x4CA0, assigned},
	{0xFE95, 0xE859, 0x4CA1, assigned},
	{0xFE96, 0xE85A, 0x4C77, assigned},
	{0xFE97, 0xE85B, 0x4CA2, assigned},
	{0xFE98, 0xE85C, 0x4D13, assigned},
	{0xFE99, 0xE85D, 0x4D14, assigned},
	{0xFE9A, 0xE85E, 0x4D15, assigned},
	{0xFE9B, 0xE85F, 0x4D16, assigned},
	{0xFE9C, 0xE860, 0x4D17, assigned},
	{0xFE9D, 0xE861, 0x4D18, assigned},
	{0xFE9E, 0xE862, 0x4D19, assigned},
	{0xFE9F, 0xE863, 0x4DAE, assigned},
	{0xFEA0, 0xE864, 0x9FBB, swapped2022},
}

// index-gb18030-ranges of the WHATWG Encoding Standard (2024-09-18): the four-byte pointer at which each run of
// consecutive code points starts (GB 18030-2000).
var gbRanges = [...]struct {
	pointer uint32
	code    rune
}{
	{0, 0x0080},
	{36, 0x00A5},
	{38, 0x00A9},
	{45, 0x00B2},
	{50, 0x00B8},
	{81, 0x00D8},
	{89, 0x00E2},
	{95, 0x00EB},
	{96, 0x00EE},
	{100, 0x00F4},
	{103, 0x00F8},
	{104, 0x00FB},
	{105, 0x00FD},
	{109, 0x0102},
	{126, 0x0114},
	{133, 0x011C},
	{148, 0x012C},
	{172, 0x0145},
	{175, 0x0149},
	{179, 0x014E},
	{208, 0x016C},
	{306, 0x01CF},
	{307, 0x01D1},
	{308, 0x01D3},
	{309, 0x01D5},
	{310, 0x01D7},
	{311, 0x01D9},
	{312, 0x01DB},
	{313, 0x01DD},
	{341, 0x01FA},
	{428, 0x0252},
	{443, 0x0262},
	{544, 0x02C8},
	{545, 0x02CC},
	{558, 0x02DA},
	{741, 0x03A2},
	{742, 0x03AA},
	{749, 0x03C2},
	{750, 0x03CA},
	{805, 0x0402},
	{819, 0x0450},
	{820, 0x0452},
	{7922, 0x2011},
	{7924, 0x2017},
	{7925, 0x201A},
	{7927, 0x201E},
	{7934, 0x2027},
	{7943, 0x2031},
	{7944, 0x2034},
	{7945, 0x2036},
	{7950, 0x203C},
	{8062, 0x20AD},
	{8148, 0x2104},
	{8149, 0x2106},
	{8152, 0x210A},
	{8164, 0x2117},
	{8174, 0x2122},
	{8236, 0x216C},
	{8240, 0x217A},
	{8262, 0x2194},
	{8264, 0x219A},
	{8374, 0x2209},
	{8380, 0x2210},
	{8381, 0x2212},
	{8384, 0x2216},
	{8388, 0x221B},
	{8390, 0x2221},
	{8392, 0x2224},
	{8393, 0x2226},
	{8394, 0x222C},
	{8396, 0x222F},
	{8401, 0x2238},
	{8406, 0x223E},
	{8416, 0x2249},
	{8419, 0x224D},
	{8424, 0x2253},
	{8437, 0x2262},
	{8439, 0x2268},
	{8445, 0x2270},
	{8482, 0x2296},
	{8485, 0x229A},
	{8496, 0x22A6},
	{8521, 0x22C0},
	{8603, 0x2313},
	{8936, 0x246A},
	{8946, 0x249C},
	{9046, 0x254C},
	{9050, 0x2574},
	{9063, 0x2590},
	{9066, 0x2596},
	{9076, 0x25A2},
	{9092, 0x25B4},
	{9100, 0x25BE},
	{9108, 0x25C8},
	{9111, 0x25CC},
	{9113, 0x25D0},
	{9131, 0x25E6},
	{9162, 0x2607},
	{9164, 0x260A},
	{9218, 0x2641},
	{9219, 0x2643},
	{11329, 0x2E82},
	{11331, 0x2E85},
	{11334, 0x2E89},
	{11336, 0x2E8D},
	{11346, 0x2E98},
	{11361, 0x2EA8},
	{11363, 0x2EAB},
	{11366, 0x2EAF},
	{11370, 0x2EB4},
	{11372, 0x2EB8},
	{11375, 0x2EBC},
	{11389, 0x2ECB},
	{11682, 0x2FFC},
	{11686, 0x3004},
	{11687, 0x3018},
	{11692, 0x301F},
	{11694, 0x302A},
	{11714, 0x303F},
	{11716, 0x3094},
	{11723, 0x309F},
	{11725, 0x30F7},
	{11730, 0x30FF},
	{11736, 0x312A},
	{11982, 0x322A},
	{11989, 0x3232},
	{12102, 0x32A4},
	{12336, 0x3390},
	{12348, 0x339F},
	{12350, 0x33A2},
	{12384, 0x33C5},
	{12393, 0x33CF},
	{12395, 0x33D3},
	{12397, 0x33D6},
	{12510, 0x3448},
	{12553, 0x3474},
	{12851, 0x359F},
	{12962, 0x360F},
	{12973, 0x361B},
	{13738, 0x3919},
	{13823, 0x396F},
	{13919, 0x39D1},
	{13933, 0x39E0},
	{14080, 0x3A74},
	{14298, 0x3B4F},
	{14585, 0x3C6F},
	{14698, 0x3CE1},
	{15583, 0x4057},
	{15847, 0x4160},
	{16318, 0x4338},
	{16434, 0x43AD},
	{16438, 0x43B2},
	{16481, 0x43DE},
	{16729, 0x44D7},
	{17102, 0x464D},
	{17122, 0x4662},
	{17315, 0x4724},
	{17320, 0x472A},
	{17402, 0x477D},
	{17418, 0x478E},
	{17859, 0x4948},
	{17909, 0x497B},
	{17911, 0x497E},
	{17915, 0x4984},
	{17916, 0x4987},
	{17936, 0x499C},
	{17939, 0x49A0},
	{17961, 0x49B8},
	{18664, 0x4C78},
	{18703, 0x4CA4},
	{18814, 0x4D1A},
	{18962, 0x4DAF},
	{19043, 0x9FA6},
	{33469, 0xE76C},
	{33470, 0xE7C8},
	{33471, 0xE7E7},
	{33484, 0xE815},
	{33485, 0xE819},
	{33490, 0xE81F},
	{33497, 0xE827},
	{33501, 0xE82D},
	{33505, 0xE833},
	{33513, 0xE83C},
	{33520, 0xE844},
	{33536, 0xE856},
	{33550, 0xE865},
	{37845, 0xF92D},
	{37921, 0xF97A},
	{37948, 0xF996},
	{38029, 0xF9E8},
	{38038, 0xF9F2},
	{38064, 0xFA10},
	{38065, 0xFA12},
	{38066, 0xFA15},
	{38069, 0xFA19},
	{38075, 0xFA22},
	{38076, 0xFA25},
	{38078, 0xFA2A},
	{39108, 0xFE32},
	{39109, 0xFE45},
	{39113, 0xFE53},
	{39114, 0xFE58},
	{39115, 0xFE67},
	{39116, 0xFE6C},
	{39265, 0xFF5F},
	{39394, 0xFFE6},
	{189000, 0x10000},
}

type gbTable struct {
	decode [23940]rune
	encode [0x10000]uint16
}

var gbTables = lazy[*gbTable]{build: buildGB}

func gbPointer(lead, trail byte) int {
	offset := 0x40
	if trail >= 0x7F { // equivalent mutant: CONDITIONALS_BOUNDARY: 0x7F is no trail byte; callers pass none
		offset = 0x41
	}
	return (int(lead)-0x81)*190 + int(trail) - offset
}

// golang.org/x/text v0.44.0 decodes the user-defined areas and the codes in gbPrivateUse to U+FFFD and agrees with
// index-gb18030 of the WHATWG Encoding Standard everywhere else; that index maps 0xA3 0xA0 to U+3000 instead of
// the user-defined U+E5E5.
func buildGB() *gbTable {
	t := &gbTable{}
	special := map[int]int{}
	for i, e := range gbPrivateUse {
		special[gbPointer(byte(e.code>>8), byte(e.code&0xFF))] = i
	}
	d := simplifiedchinese.GB18030.NewDecoder()
	buf := make([]byte, 8)
	pua := rune(0xE766)
	for p := range t.decode {
		lead, trail := low(p/190+0x81), low(p%190)
		if trail < 0x3F {
			trail += 0x40
		} else {
			trail += 0x41
		}
		n, _, _ := d.Transform(buf, []byte{lead, trail}, true)
		r, _ := utf8.DecodeRune(buf[:n])
		_, isSpecial := special[p]
		switch {
		case lead >= 0xAA && lead <= 0xAF && trail >= 0xA1:
			r = 0xE000 + rune(lead-0xAA)*94 + rune(trail-0xA1)
		case lead >= 0xF8 && trail >= 0xA1:
			r = 0xE234 + rune(lead-0xF8)*94 + rune(trail-0xA1)
		case lead == 0xA3 && trail == 0xA0:
			r = 0x3000
		case lead >= 0xA1 && lead <= 0xA7 && trail <= 0xA0:
			r = 0xE4C6 + rune(lead-0xA1)*96 + rune(trail-0x40)
			if trail > 0x7F { // equivalent mutant: CONDITIONALS_BOUNDARY: no pointer has trail byte 0x7F
				r--
			}
		case isSpecial || r == utf8.RuneError:
			r = pua
			pua++
			if i, ok := special[p]; ok && gbPrivateUse[i].kind != kept {
				r = gbPrivateUse[i].std
			}
		}
		t.decode[p] = r
	}
	// index-gb18030 of the WHATWG Encoding Standard (2024-09-18) has BMP code points only.
	for p := len(t.decode) - 1; p >= 0; p-- {
		t.encode[t.decode[p]] = uint16(p + 1)
	}
	return t
}

func gbRangesCode(pointer uint32) rune {
	if pointer > 39419 && pointer < 189000 || pointer > 1237575 {
		return -1
	}
	if pointer == 7457 {
		return 0xE7C7
	}
	i := len(gbRanges) - 1
	for gbRanges[i].pointer > pointer {
		i--
	}
	return gbRanges[i].code + rune(pointer-gbRanges[i].pointer)
}

func gbRangesPointer(r rune) uint32 {
	if r == 0xE7C7 {
		return 7457
	}
	i := len(gbRanges) - 1
	for gbRanges[i].code > r {
		i--
	}
	return gbRanges[i].pointer + uint32((r-gbRanges[i].code)&0x1FFFFF)
}

// The gb18030 decoder of the WHATWG Encoding Standard, section 10.2.1, including where a failed sequence resumes.
func decodeGB18030(b []byte) string {
	t := gbTables.get()
	out := make([]byte, 0, len(b)*3/2) // equivalent mutant: ARITHMETIC_BASE: only the capacity
	for i := 0; i < len(b); {
		c := b[i]
		switch {
		case c < 0x80:
			out = append(out, c)
			i++
			continue
		case c == 0x80:
			out = utf8.AppendRune(out, 0x20AC)
			i++
			continue
		case c == 0xFF:
			out = utf8.AppendRune(out, utf8.RuneError)
			i++
			continue
		}
		if i+1 >= len(b) {
			out = utf8.AppendRune(out, utf8.RuneError)
			break
		}
		c2 := b[i+1]
		if c2 >= 0x30 && c2 <= 0x39 {
			if i+2 >= len(b) || i+3 >= len(b) && b[i+2] >= 0x81 && b[i+2] <= 0xFE {
				out = utf8.AppendRune(out, utf8.RuneError)
				break
			}
			if b[i+2] < 0x81 || b[i+2] > 0xFE || b[i+3] < 0x30 || b[i+3] > 0x39 {
				out = utf8.AppendRune(out, utf8.RuneError)
				i++
				continue
			}
			p := ((uint32(c-0x81)*10+uint32(c2-0x30))*126+uint32(b[i+2]-0x81))*10 + uint32(b[i+3]-0x30)
			r := gbRangesCode(p)
			if r < 0 { // equivalent mutant: CONDITIONALS_BOUNDARY: a range starts at U+0080, never U+0000
				r = utf8.RuneError
			}
			out = utf8.AppendRune(out, r)
			i += 4
			continue
		}
		if c2 >= 0x40 && c2 <= 0x7E || c2 >= 0x80 && c2 <= 0xFE {
			out = utf8.AppendRune(out, t.decode[gbPointer(c, c2)])
			i += 2
			continue
		}
		out = utf8.AppendRune(out, utf8.RuneError)
		if c2 < 0x80 { // equivalent mutant: CONDITIONALS_BOUNDARY: 0x80 is a trail byte, taken above
			i++
		} else {
			i += 2
		}
	}
	return string(out)
}

// The gb18030 and gbk encoders of the WHATWG Encoding Standard, section 10.2.2.
func encodeGB18030(s string, gbk bool) ([]byte, int) {
	t := gbTables.get()
	out := make([]byte, 0, len(s))
	bad := 0
	for _, r := range s {
		switch {
		case r < 0x80:
			out = append(out, low(int(r)))
			continue
		case r == 0xE5E5:
			out = append(out, '?')
			bad++
			continue
		case gbk && r == 0x20AC:
			out = append(out, 0x80)
			continue
		}
		if code, ok := gbSwapped(r); ok {
			out = append(out, byte(code>>8), byte(code&0xFF))
			continue
		}
		if r < 0x10000 {
			if p := t.encode[r]; p != 0 {
				p--
				trail := low(int(p % 190))
				if trail < 0x3F {
					trail += 0x40
				} else {
					trail += 0x41
				}
				out = append(out, low(int(p/190+0x81)), trail)
				continue
			}
		}
		if gbk {
			out = append(out, '?')
			bad++
			continue
		}
		p := gbRangesPointer(r)
		out = append(out, low(int(p/12600+0x81)), low(int(p/1260%10+0x30)), low(int(p/10%126+0x81)), low(int(p%10+0x30)))
	}
	return out, bad
}

func gbSwapped(r rune) (uint16, bool) {
	if r < 0xE78D || r > 0xE864 { // equivalent mutant: INVERT_LOGICAL: the range only skips a search that finds nothing outside it
		return 0, false
	}
	for _, e := range gbPrivateUse {
		if e.pua == r && e.kind == swapped2022 {
			return e.code, true
		}
	}
	return 0, false
}
