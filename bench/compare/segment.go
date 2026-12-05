package compare

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"sync"

	"github.com/go-ego/gse"
	"github.com/wangbin/jiebago"
	jiebagoPos "github.com/wangbin/jiebago/posseg"
	"github.com/yanyiwu/gojieba"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/lexical/data"
	"github.com/ZhijieGears/lexical/ops"
)

var Jieba = sync.OnceValue(func() *ops.Jieba {
	j, err := data.JiebaOf(packs("jieba")[datapack.LangUnit+"zh"])
	if err != nil {
		panic(err)
	}
	return j
})

func jiebaDict() string { return filepath.Join(sources("jieba"), "dict.txt") }

func tagged(c map[string]any) bool { return param(c, "part_of_speech", false) }

func isChinese(c map[string]any) bool { return ops.SegmentLanguage(param(c, "language", "")) == "zh" }

func wordsJSON(texts, tags []string) string {
	out := make([]map[string]string, len(texts))
	for i, t := range texts {
		out[i] = map[string]string{"text": t}
		if tags != nil {
			out[i]["tag"] = tags[i]
		}
	}
	b, err := json.Marshal(out)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func ownSegment(c map[string]any, v string) string {
	ws := Jieba().Cut(v, tagged(c))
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

var GSE = sync.OnceValue(func() *gse.Segmenter {
	var s gse.Segmenter
	if err := s.LoadDict(jiebaDict()); err != nil {
		panic(err)
	}
	return &s
})

func gseSegment(c map[string]any, v string) string {
	if !tagged(c) {
		return wordsJSON(GSE().Cut(v, true), nil)
	}
	var texts, tags []string
	for _, p := range GSE().Pos(v) {
		texts, tags = append(texts, p.Text), append(tags, p.Pos)
	}
	return wordsJSON(texts, tags)
}

var GoJieba = sync.OnceValue(func() *gojieba.Jieba { return gojieba.NewJieba() })

func gojiebaSegment(c map[string]any, v string) string {
	if !tagged(c) {
		return wordsJSON(GoJieba().Cut(v, true), nil)
	}
	var texts, tags []string
	for _, wt := range GoJieba().Tag(v) {
		i := strings.LastIndexByte(wt, '/')
		texts, tags = append(texts, wt[:i]), append(tags, wt[i+1:])
	}
	return wordsJSON(texts, tags)
}

var JiebaGo = sync.OnceValues(func() (*jiebago.Segmenter, *jiebagoPos.Segmenter) {
	var s jiebago.Segmenter
	var p jiebagoPos.Segmenter
	if err := s.LoadDictionary(jiebaDict()); err != nil {
		panic(err)
	}
	if err := p.LoadDictionary(jiebaDict()); err != nil {
		panic(err)
	}
	return &s, &p
})

func jiebagoSegment(c map[string]any, v string) string {
	s, p := JiebaGo()
	var texts, tags []string
	if !tagged(c) {
		for w := range s.Cut(v, true) {
			texts = append(texts, w)
		}
		return wordsJSON(texts, nil)
	}
	for w := range p.Cut(v, true) {
		texts, tags = append(texts, w.Text()), append(tags, w.Pos())
	}
	return wordsJSON(texts, tags)
}

var segmentCandidates = []Candidate{
	{Own, ownSegment, "own"},
	{"go-ego/gse", gseSegment, "gse"},
	{"yanyiwu/gojieba", gojiebaSegment, "gojieba"},
	{"wangbin/jiebago", jiebagoSegment, "jiebago"},
}
