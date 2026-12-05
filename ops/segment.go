package ops

import (
	"golang.org/x/text/language"

	"github.com/ZhijieGears/lexical/gen"
)

func SegmentLanguage(tag string) string {
	t, err := language.All.Parse(tag)
	if err != nil {
		return ""
	}
	switch b, _ := t.Base(); b.String() {
	case "zh":
		return "zh"
	case "ja":
		return "ja"
	}
	return ""
}

func SegmentWith(seg func(text string, tags bool) []Word, tags bool, v string) gen.SegmentResult {
	if seg == nil {
		return gen.SegmentResult{Reason: gen.NewOptSegmentResultReason(gen.SegmentResultReasonUnsupportedLanguage)}
	}
	words := seg(v, tags)
	out := make([]gen.SegmentResultWordsItem, len(words))
	for i, w := range words {
		out[i] = gen.SegmentResultWordsItem{Text: w.Text}
		if tags {
			out[i].Tag = gen.NewOptString(w.Tag)
		}
	}
	return gen.SegmentResult{Words: out}
}
