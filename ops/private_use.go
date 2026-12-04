package ops

import (
	"strings"

	"github.com/ZhijieGears/lexical/gen"
)

func MapPrivateUse(_ gen.PrivateUseRequestMapping, s string) gen.PrivateUseResult {
	mapped := 0
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r >= 0xE76C && r <= 0xE864 {
			for _, e := range gbPrivateUse {
				if e.pua == r {
					r = e.std
					mapped++
					break
				}
			}
		}
		b.WriteRune(r)
	}
	return gen.PrivateUseResult{Text: b.String(), Mapped: mapped}
}
