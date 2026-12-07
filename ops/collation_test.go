package ops

import "testing"

// HanPrimaryOf numbers the ideographs of FractionalUCA.txt's ranges one after another, in the order of the ranges.
func TestHanPrimaryOfCountsAcrossRanges(t *testing.T) {
	d := CollationData{Han: [][2]rune{{0x4e00, 0x9fff}, {0x3400, 0x4dbf}}}
	for r, want := range map[rune]int{0x4e00: 0, 0x4e01: 1, 0x9fff: 0x51ff, 0x3400: 0x5200, 0x4dbf: 0x5200 + 0x19bf} {
		if p, ok := d.HanPrimaryOf(r); !ok || p != hanPrimary(want) {
			t.Errorf("HanPrimaryOf(%U) = %x, %v; want %x", r, p, ok, hanPrimary(want))
		}
	}
	for _, r := range []rune{0x4dff, 0xa000, 0x33ff, 'a'} {
		if _, ok := d.HanPrimaryOf(r); ok {
			t.Errorf("HanPrimaryOf(%U) found outside the ranges", r)
		}
	}
}
