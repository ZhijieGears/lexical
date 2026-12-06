package gojieba

import (
	"strings"
	"sync"

	"github.com/yanyiwu/gojieba"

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

var segmenter = sync.OnceValue(func() *gojieba.Jieba { return gojieba.NewJieba() })

func Run(in any) any {
	x, _ := in.(input)
	if !x.tagged {
		return words(segmenter().Cut(x.value, true), nil)
	}
	var texts, tags []string
	for _, wt := range segmenter().Tag(x.value) {
		i := strings.LastIndexByte(wt, '/')
		texts, tags = append(texts, wt[:i]), append(tags, wt[i+1:])
	}
	return words(texts, tags)
}
