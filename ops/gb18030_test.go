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
