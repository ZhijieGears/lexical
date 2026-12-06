package jiebago

import (
	"path/filepath"
	"sync"

	"github.com/wangbin/jiebago"
	"github.com/wangbin/jiebago/posseg"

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

// dict is jieba 0.42.1's dict.txt, as the data package jieba-lang-zh archives it.
func dict() string { return filepath.Join(cases.Root(), "data", "jieba", "sources", "dict.txt") }

var segmenters = sync.OnceValues(func() (*jiebago.Segmenter, *posseg.Segmenter) {
	var s jiebago.Segmenter
	var p posseg.Segmenter
	if err := s.LoadDictionary(dict()); err != nil {
		panic(err)
	}
	if err := p.LoadDictionary(dict()); err != nil {
		panic(err)
	}
	return &s, &p
})

func Run(in any) any {
	x, _ := in.(input)
	s, p := segmenters()
	var texts, tags []string
	if !x.tagged {
		for w := range s.Cut(x.value, true) {
			texts = append(texts, w)
		}
		return words(texts, nil)
	}
	for w := range p.Cut(x.value, true) {
		texts, tags = append(texts, w.Text()), append(tags, w.Pos())
	}
	return words(texts, tags)
}
