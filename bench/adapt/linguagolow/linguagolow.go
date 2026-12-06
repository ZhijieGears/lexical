package linguagolow

import (
	"strings"
	"sync"

	"github.com/pemistahl/lingua-go"

	"github.com/ZhijieGears/lexical/bench/cases"
)

// Detector has lingua-go v1.4.0's models of all its languages loaded, in its low accuracy mode, before the first value, as the Gear loads its
// own.
var Detector = sync.OnceValue(func() lingua.LanguageDetector {
	return lingua.NewLanguageDetectorBuilder().FromAllLanguages().WithPreloadedLanguageModels().WithLowAccuracyMode().Build()
})

func Prepare(c map[string]any) any { return cases.Value(c) }

func Run(in any) any {
	v, _ := in.(string)
	l, ok := Detector().DetectLanguageOf(v)
	if !ok {
		return map[string]any{}
	}
	return map[string]any{"language": strings.ToLower(l.IsoCode639_1().String())}
}
