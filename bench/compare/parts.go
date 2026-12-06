package compare

import (
	"encoding/json"
	"fmt"
	"slices"

	"github.com/ZhijieGears/devkit/go/bench"

	"github.com/ZhijieGears/lexical/bench/adapt/dateparse"
	"github.com/ZhijieGears/lexical/bench/adapt/godateparser"
	"github.com/ZhijieGears/lexical/bench/adapt/gojieba"
	"github.com/ZhijieGears/lexical/bench/adapt/gojpkana"
	"github.com/ZhijieGears/lexical/bench/adapt/gomoji"
	"github.com/ZhijieGears/lexical/bench/adapt/gomojimoji"
	"github.com/ZhijieGears/lexical/bench/adapt/gopinyin"
	"github.com/ZhijieGears/lexical/bench/adapt/gse"
	"github.com/ZhijieGears/lexical/bench/adapt/iuliia"
	"github.com/ZhijieGears/lexical/bench/adapt/jiebago"
	"github.com/ZhijieGears/lexical/bench/adapt/kagome"
	"github.com/ZhijieGears/lexical/bench/adapt/kanatools"
	"github.com/ZhijieGears/lexical/bench/adapt/krconv"
	"github.com/ZhijieGears/lexical/bench/adapt/linguago"
	"github.com/ZhijieGears/lexical/bench/adapt/linguagolow"
	"github.com/ZhijieGears/lexical/bench/adapt/liuzl"
	"github.com/ZhijieGears/lexical/bench/adapt/longbridge"
	"github.com/ZhijieGears/lexical/bench/adapt/mahoniadecode"
	"github.com/ZhijieGears/lexical/bench/adapt/mahoniaencode"
	"github.com/ZhijieGears/lexical/bench/adapt/ownchinese"
	"github.com/ZhijieGears/lexical/bench/adapt/owndate"
	"github.com/ZhijieGears/lexical/bench/adapt/owndecode"
	"github.com/ZhijieGears/lexical/bench/adapt/owndetect"
	"github.com/ZhijieGears/lexical/bench/adapt/ownencode"
	"github.com/ZhijieGears/lexical/bench/adapt/ownnormalize"
	"github.com/ZhijieGears/lexical/bench/adapt/ownpinyin"
	"github.com/ZhijieGears/lexical/bench/adapt/ownprivateuse"
	"github.com/ZhijieGears/lexical/bench/adapt/ownromanize"
	"github.com/ZhijieGears/lexical/bench/adapt/ownsegment"
	"github.com/ZhijieGears/lexical/bench/adapt/ownsort"
	"github.com/ZhijieGears/lexical/bench/adapt/translit"
	"github.com/ZhijieGears/lexical/bench/adapt/whatlanggo"
	"github.com/ZhijieGears/lexical/bench/adapt/xtextcollate"
	"github.com/ZhijieGears/lexical/bench/adapt/xtextdecode"
	"github.com/ZhijieGears/lexical/bench/adapt/xtextencode"
	"github.com/ZhijieGears/lexical/bench/adapt/xtextnorm"
	"github.com/ZhijieGears/lexical/bench/adapt/xtextwidth"
	"github.com/ZhijieGears/lexical/bench/adapt/yosida95"
	"github.com/ZhijieGears/lexical/bench/cases"
	"github.com/ZhijieGears/lexical/internal/casejson"
)

const Own = "自己写"

type Candidate struct {
	Name string
	// Footprint names the footprint program of a timed candidate; a candidate that failed fit (launchpad
	// docs/platform/gears.md section 2.3) has none, is left out of the benchmark and only has its cases counted.
	Footprint string
	Prepare   func(c map[string]any) any
	Run       func(in any) any
	Same      bool
}

func (c Candidate) Input(k map[string]any) any {
	if c.Prepare == nil {
		return k
	}
	return c.Prepare(k)
}

type Part struct {
	Name  string
	Input []string
	Check func(got any, k map[string]any) bool
	// Candidates list the timed candidates first, so that a candidate's index in bench/list is its index in the
	// benchmark.
	Candidates []Candidate
}

func Find(names []string) ([]Part, error) {
	if len(names) == 0 {
		return Parts, nil
	}
	var out []Part
	for _, n := range names {
		i := slices.IndexFunc(Parts, func(p Part) bool { return p.Name == n })
		if i < 0 {
			return nil, fmt.Errorf("no part named %q", n)
		}
		out = append(out, Parts[i])
	}
	return out, nil
}

// Parts are the parts of candidates.yaml with their candidates. Only 语言识别 has two candidates that pass fit (it is
// a rate part); in the others only the Gear's own implementation does, so their candidates are untimed.
var Parts = []Part{
	{Name: "全角与半角", Check: field("text"), Candidates: []Candidate{
		{Name: Own, Prepare: ownnormalize.Prepare, Run: ownnormalize.Run},
		{Name: "golang.org/x/text width", Prepare: xtextwidth.Prepare, Run: xtextwidth.Run},
		{Name: "ktnyt/go-moji", Prepare: gomoji.Prepare, Run: gomoji.Run},
		{Name: "rusq/gomojimoji", Prepare: gomojimoji.Prepare, Run: gomojimoji.Run},
	}},
	{Name: "数字与空白", Check: field("text"), Candidates: []Candidate{
		{Name: Own, Prepare: ownnormalize.Prepare, Run: ownnormalize.Run},
	}},
	{Name: "Unicode 规范形式", Check: field("text"), Candidates: []Candidate{
		{Name: "golang.org/x/text unicode/norm", Prepare: xtextnorm.Prepare, Run: xtextnorm.Run},
	}},
	{Name: "GB 18030 与 GBK 的解码", Check: field("text"), Candidates: []Candidate{
		{Name: Own, Prepare: owndecode.Prepare, Run: owndecode.Run},
		{Name: "golang.org/x/text encoding", Prepare: xtextdecode.Prepare, Run: xtextdecode.Run},
		{Name: "axgle/mahonia", Prepare: mahoniadecode.Prepare, Run: mahoniadecode.Run},
	}},
	{Name: "GB 18030 与 GBK 的编码", Check: field("data"), Candidates: []Candidate{
		{Name: Own, Prepare: ownencode.Prepare, Run: ownencode.Run},
		{Name: "golang.org/x/text encoding", Prepare: xtextencode.Prepare, Run: xtextencode.Run},
		{Name: "axgle/mahonia", Prepare: mahoniaencode.Prepare, Run: mahoniaencode.Run},
	}},
	{Name: "Big5、EUC-KR 与日文编码的解码", Check: field("text"), Candidates: []Candidate{
		{Name: Own, Prepare: owndecode.Prepare, Run: owndecode.Run},
		{Name: "golang.org/x/text encoding", Prepare: xtextdecode.Prepare, Run: xtextdecode.Run},
		{Name: "axgle/mahonia", Prepare: mahoniadecode.Prepare, Run: mahoniadecode.Run},
	}},
	{Name: "Big5、EUC-KR 与日文编码的编码", Check: field("data"), Candidates: []Candidate{
		{Name: Own, Prepare: ownencode.Prepare, Run: ownencode.Run},
		{Name: "golang.org/x/text encoding", Prepare: xtextencode.Prepare, Run: xtextencode.Run},
		{Name: "axgle/mahonia", Prepare: mahoniaencode.Prepare, Run: mahoniaencode.Run},
	}},
	{Name: "单字节编码、UTF-8 与 UTF-16", Check: field("text"), Candidates: []Candidate{
		{Name: Own, Prepare: owndecode.Prepare, Run: owndecode.Run},
		{Name: "golang.org/x/text encoding", Prepare: xtextdecode.Prepare, Run: xtextdecode.Run},
	}},
	{Name: "Unicode 排序与各语言的规则", Check: field("order"), Candidates: []Candidate{
		{Name: Own, Prepare: ownsort.Prepare, Run: ownsort.Run},
		{Name: "golang.org/x/text collate", Prepare: xtextcollate.Prepare, Run: xtextcollate.Run},
	}},
	{Name: "排序 1000 个值", Check: field("order"), Candidates: []Candidate{
		{Name: Own, Prepare: ownsort.Prepare, Run: ownsort.Run},
		{Name: "golang.org/x/text collate", Prepare: xtextcollate.Prepare, Run: xtextcollate.Run},
	}},
	{Name: "繁简转换", Check: field("text"), Candidates: []Candidate{
		{Name: Own, Prepare: ownchinese.Prepare, Run: ownchinese.Run},
		{Name: "longbridgeapp/opencc", Prepare: longbridge.Prepare, Run: longbridge.Run},
		{Name: "liuzl/gocc", Prepare: liuzl.Prepare, Run: liuzl.Run},
	}},
	{Name: "汉字转拼音", Check: field("text"), Candidates: []Candidate{
		{Name: Own, Prepare: ownpinyin.Prepare, Run: ownpinyin.Run},
		{Name: "mozillazg/go-pinyin", Prepare: gopinyin.Prepare, Run: gopinyin.Run},
	}},
	{Name: "平假名与片假名、假名转罗马字", Check: field("text"), Candidates: []Candidate{
		{Name: Own, Prepare: ownromanize.Prepare, Run: ownromanize.Run},
		{Name: "goark/krconv", Prepare: krconv.Prepare, Run: krconv.Run},
		{Name: "mochi-co/kana-tools", Prepare: kanatools.Prepare, Run: kanatools.Run},
		{Name: "gojp/kana", Prepare: gojpkana.Prepare, Run: gojpkana.Run},
		{Name: "yosida95/romaji", Prepare: yosida95.Prepare, Run: yosida95.Run},
	}},
	{Name: "谚文转罗马字", Check: field("text"), Candidates: []Candidate{
		{Name: Own, Prepare: ownromanize.Prepare, Run: ownromanize.Run},
	}},
	{Name: "西里尔字母的拉丁转写", Check: field("text"), Candidates: []Candidate{
		{Name: Own, Prepare: ownromanize.Prepare, Run: ownromanize.Run},
		{Name: "mehanizm/iuliia-go", Prepare: iuliia.Prepare, Run: iuliia.Run},
		{Name: "essentialkaos/translit", Prepare: translit.Prepare, Run: translit.Run},
	}},
	{Name: "日期的写法", Check: field("date"), Candidates: []Candidate{
		{Name: Own, Prepare: owndate.Prepare, Run: owndate.Run},
		{Name: "markusmobius/go-dateparser", Prepare: godateparser.Prepare, Run: godateparser.Run},
		{Name: "araddon/dateparse", Prepare: dateparse.Prepare, Run: dateparse.Run},
	}},
	{Name: "中文分词", Check: field("words"), Candidates: []Candidate{
		{Name: Own, Prepare: ownsegment.Prepare, Run: ownsegment.Run},
		{Name: "go-ego/gse", Prepare: gse.Prepare, Run: gse.Run},
		{Name: "yanyiwu/gojieba", Prepare: gojieba.Prepare, Run: gojieba.Run},
		{Name: "wangbin/jiebago", Prepare: jiebago.Prepare, Run: jiebago.Run},
	}},
	{Name: "中文词性", Check: field("words"), Candidates: []Candidate{
		{Name: Own, Prepare: ownsegment.Prepare, Run: ownsegment.Run},
		{Name: "go-ego/gse", Prepare: gse.Prepare, Run: gse.Run},
		{Name: "yanyiwu/gojieba", Prepare: gojieba.Prepare, Run: gojieba.Run},
		{Name: "wangbin/jiebago", Prepare: jiebago.Prepare, Run: jiebago.Run},
	}},
	{Name: "日文分词", Check: field("words"), Candidates: []Candidate{
		{Name: Own, Prepare: ownsegment.Prepare, Run: ownsegment.Run},
		{Name: "ikawaha/kagome", Prepare: kagome.Prepare, Run: kagome.Run},
	}},
	{Name: "日文词性", Check: field("words"), Candidates: []Candidate{
		{Name: Own, Prepare: ownsegment.Prepare, Run: ownsegment.Run},
		{Name: "ikawaha/kagome", Prepare: kagome.Prepare, Run: kagome.Run},
	}},
	{Name: "语言识别", Check: field("language"), Candidates: []Candidate{
		{Name: Own, Footprint: "own", Prepare: owndetect.Prepare, Run: owndetect.Run},
		{Name: "abadojack/whatlanggo", Footprint: "whatlanggo", Prepare: whatlanggo.Prepare, Run: whatlanggo.Run},
		{Name: "pemistahl/lingua-go", Footprint: "lingua-go", Prepare: linguago.Prepare, Run: linguago.Run},
		{Name: "pemistahl/lingua-go（低精度模式）", Footprint: "lingua-go-low", Prepare: linguagolow.Prepare, Run: linguagolow.Run},
	}},
	{Name: "私用区码位映射", Check: field("text"), Candidates: []Candidate{
		{Name: Own, Prepare: ownprivateuse.Prepare, Run: ownprivateuse.Run},
	}},
}

// Timed are the candidates the benchmark runs.
func (p Part) Timed() []Candidate {
	return slices.DeleteFunc(slices.Clone(p.Candidates), func(c Candidate) bool { return c.Footprint == "" })
}

// OwnIndex is the Gear's own implementation among the timed candidates, -1 when it is not one of them.
func (p Part) OwnIndex() int {
	return slices.IndexFunc(p.Timed(), func(c Candidate) bool { return c.Name == Own })
}

func (p Part) Cases(root string) ([]map[string]any, []string, error) {
	src, err := cases.Of(p.Name)
	if err != nil {
		return nil, nil, err
	}
	return src.Read(p.Name, root)
}

func (p Part) BenchCandidates(cs []map[string]any, echo []string) []bench.Candidate {
	timed := p.Timed()
	out := make([]bench.Candidate, len(timed))
	for i, c := range timed {
		out[i] = bench.Candidate{Calls: make([]func(), len(cs)), Pass: make([]bool, len(cs)), Same: c.Same}
		for j, k := range cs {
			in := c.Input(k)
			out[i].Calls[j] = func() { c.Run(in) }
			out[i].Pass[j] = p.Passes(c, in, k, echo)
		}
	}
	return out
}

func (p Part) Passes(c Candidate, in any, k map[string]any, echo []string) (pass bool) {
	defer func() {
		if recover() != nil {
			pass = false
		}
	}()
	if p.Check != nil {
		return p.Check(c.Run(in), k)
	}
	return casejson.Matches(c.Run(in), k, p.Input, echo)
}

// field compares only the result field a part is about: the libraries give that field alone (the text, not the count
// of replacements decodeText also gives); a field missing on both sides is the same.
func field(name string) func(got any, k map[string]any) bool {
	return func(got any, k map[string]any) bool {
		g, err := asJSON(got)
		return err == nil && casejson.Same(g[name], k[name])
	}
}

func asJSON(v any) (map[string]any, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	err = casejson.Decode(b, &out)
	return out, err
}
