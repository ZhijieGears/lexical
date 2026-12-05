package compare

import (
	"strings"
	"sync"

	"github.com/ikawaha/kagome-dict/ipa"
	"github.com/ikawaha/kagome/v2/tokenizer"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/lexical/data"
	"github.com/ZhijieGears/lexical/ops"
)

var IPADIC = sync.OnceValue(func() *ops.MeCab {
	m, err := data.MeCabOf(packs("ipadic")[datapack.LangUnit+"ja"])
	if err != nil {
		panic(err)
	}
	return m
})

func isJapanese(c map[string]any) bool { return ops.SegmentLanguage(param(c, "language", "")) == "ja" }

func ownJapanese(c map[string]any, v string) string {
	ws := IPADIC().Cut(v, tagged(c))
	texts := make([]string, len(ws))
	var tags []string
	for i, w := range ws {
		texts[i] = w.Text
		if tagged(c) {
			tags = append(tags, w.Tag)
		}
	}
	return wordsJSON(texts, tags)
}

var KagomeIPA = sync.OnceValue(func() *tokenizer.Tokenizer {
	t, err := tokenizer.New(ipa.Dict(), tokenizer.OmitBosEos())
	if err != nil {
		panic(err)
	}
	return t
})

func kagomeJapanese(t func() *tokenizer.Tokenizer) func(c map[string]any, v string) string {
	return func(c map[string]any, v string) string {
		var texts, tags []string
		for _, k := range t().Tokenize(v) {
			if strings.TrimSpace(k.Surface) == "" && k.Class == tokenizer.UNKNOWN {
				continue
			}
			texts = append(texts, k.Surface)
			if tagged(c) {
				var parts []string
				for _, p := range k.POS() {
					if p != "*" {
						parts = append(parts, p)
					}
				}
				tags = append(tags, strings.Join(parts, "-"))
			}
		}
		return wordsJSON(texts, tags)
	}
}

var japaneseCandidates = []Candidate{
	{Own, ownJapanese, "own"},
	{"ikawaha/kagome", kagomeJapanese(KagomeIPA), "kagome-ipa"},
}
