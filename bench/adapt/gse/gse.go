package gse

import (
	"path/filepath"
	"sync"

	"github.com/go-ego/gse"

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

var segmenter = sync.OnceValue(func() *gse.Segmenter {
	var s gse.Segmenter
	if err := s.LoadDict(dict()); err != nil {
		panic(err)
	}
	return &s
})

func Run(in any) any {
	x, _ := in.(input)
	if !x.tagged {
		return words(segmenter().Cut(x.value, true), nil)
	}
	var texts, tags []string
	for _, p := range segmenter().Pos(x.value) {
		texts, tags = append(texts, p.Text), append(tags, p.Pos)
	}
	return words(texts, tags)
}
