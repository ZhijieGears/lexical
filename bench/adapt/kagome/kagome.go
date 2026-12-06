package kagome

import (
	"strings"
	"sync"

	"github.com/ikawaha/kagome-dict/ipa"
	"github.com/ikawaha/kagome/v2/tokenizer"

	"github.com/ZhijieGears/lexical/bench/cases"
)

// words is the words field of segmentWords; tags only with part of speech.
func words(texts, tags []string) map[string]any {
	out := make([]map[string]string, len(texts))
	for i, t := range texts {
		out[i] = map[string]string{"text": t}
		if tags != nil {
			out[i]["tag"] = tags[i]
		}
	}
	return map[string]any{"words": out}
}

type input struct {
	tagged bool
	value  string
}

func Prepare(c map[string]any) any {
	return input{cases.Param(c, "part_of_speech", false), cases.Value(c)}
}

var segmenter = sync.OnceValue(func() *tokenizer.Tokenizer {
	t, err := tokenizer.New(ipa.Dict(), tokenizer.OmitBosEos())
	if err != nil {
		panic(err)
	}
	return t
})

// Run leaves out the unknown runs of spaces, as MeCab does not give spaces as words; the tag is the IPAdic features
// before the first *.
func Run(in any) any {
	x, _ := in.(input)
	var texts, tags []string
	for _, k := range segmenter().Tokenize(x.value) {
		if strings.TrimSpace(k.Surface) == "" && k.Class == tokenizer.UNKNOWN {
			continue
		}
		texts = append(texts, k.Surface)
		if x.tagged {
			var parts []string
			for _, p := range k.POS() {
				if p != "*" {
					parts = append(parts, p)
				}
			}
			tags = append(tags, strings.Join(parts, "-"))
		}
	}
	return words(texts, tags)
}
