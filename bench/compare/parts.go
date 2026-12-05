package compare

import (
	"fmt"
	"slices"
	"strings"

	"github.com/ktnyt/go-moji"
	"github.com/rusq/gomojimoji"
	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
	"golang.org/x/text/width"

	"github.com/ZhijieGears/lexical/gen"
	"github.com/ZhijieGears/lexical/ops"
)

type Candidate struct {
	Name      string
	Run       func(c map[string]any, v string) string
	Footprint string
}

const Own = "自己写"

type Part struct {
	Name       string
	File       string
	Cases      func(c map[string]any) bool
	Want       string
	Candidates []Candidate
}

func param[T any](c map[string]any, k string, def T) T {
	p, _ := c["params"].(map[string]any)
	if v, ok := p[k].(T); ok {
		return v
	}
	return def
}

func options(c map[string]any) ops.NormalizeOptions {
	return ops.NormalizeOptions{
		Width:      gen.NormalizeRequestWidth(param(c, "width", "standard")),
		Digits:     param(c, "digits", true),
		Whitespace: param(c, "whitespace", true),
		Form:       gen.NormalizeRequestForm(param(c, "form", "NFC")),
	}
}

func normalize(c map[string]any, v string) string { return ops.Normalize(options(c), v).Text }

func widthThen(fold func(all bool, v string) string) func(c map[string]any, v string) string {
	return func(c map[string]any, v string) string {
		o := options(c)
		if o.Width != gen.NormalizeRequestWidthNone {
			v = fold(o.Width == gen.NormalizeRequestWidthAll, v)
		}
		o.Width = gen.NormalizeRequestWidthNone
		return ops.Normalize(o, v).Text
	}
}

func standardWidth(r rune) bool {
	return r >= 0xFF10 && r <= 0xFF19 || r >= 0xFF21 && r <= 0xFF3A || r >= 0xFF41 && r <= 0xFF5A ||
		r >= 0xFF61 && r <= 0xFFDC || r >= 0xFFE8 && r <= 0xFFEE
}

var standardFold = runes.If(runes.Predicate(standardWidth), width.Fold, nil)

func xtextWidth(all bool, v string) string {
	if all {
		return width.Fold.String(v)
	}
	s, _, _ := transform.String(standardFold, v)
	return s
}

func mojiWidth(all bool, v string) string {
	return moji.Convert(moji.Convert(v, moji.ZE, moji.HE), moji.HK, moji.ZK)
}

func mojimojiWidth(all bool, v string) string {
	return gomojimoji.HanToZen(gomojimoji.ZenToHan(v, gomojimoji.Kana(false)), gomojimoji.ASCII(false), gomojimoji.Digits(false))
}

func hasWidthForm(c map[string]any) bool {
	return strings.ContainsFunc(str(c["value"]), func(r rune) bool { return r == 0x3000 || r >= 0xFF01 && r <= 0xFFEE })
}

func xtextNorm(c map[string]any, v string) string {
	o := options(c)
	form := o.Form
	o.Form = gen.NormalizeRequestFormNone
	s := ops.Normalize(o, v).Text
	switch form {
	case gen.NormalizeRequestFormNFC:
		return norm.NFC.String(s)
	case gen.NormalizeRequestFormNFKC:
		return norm.NFKC.String(s)
	case gen.NormalizeRequestFormNone:
	}
	return s
}

func changesForm(c map[string]any) bool {
	switch gen.NormalizeRequestForm(param(c, "form", "NFC")) {
	case gen.NormalizeRequestFormNFC:
		return !norm.NFC.IsNormalString(str(c["value"]))
	case gen.NormalizeRequestFormNFKC:
		return !norm.NFKC.IsNormalString(str(c["value"]))
	case gen.NormalizeRequestFormNone:
	}
	return false
}

var cjk = []string{"big5", "euc-kr", "shift_jis", "euc-jp", "iso-2022-jp"}

func encodings(names ...string) func(map[string]any) bool {
	return func(c map[string]any) bool { return slices.Contains(names, param(c, "encoding", "")) }
}

func all(map[string]any) bool { return true }

func both(f, g func(map[string]any) bool) func(map[string]any) bool {
	return func(c map[string]any) bool { return f(c) && g(c) }
}

func not(f func(map[string]any) bool) func(map[string]any) bool {
	return func(c map[string]any) bool { return !f(c) }
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

var Parts = []Part{
	{"全角与半角", "normalize-text.json", hasWidthForm, "text", []Candidate{
		{Own, normalize, "own"},
		{"golang.org/x/text width", widthThen(xtextWidth), "xtext-width"},
		{"ktnyt/go-moji", widthThen(mojiWidth), "go-moji"},
		{"rusq/gomojimoji", widthThen(mojimojiWidth), "gomojimoji"},
	}},
	{"数字与空白", "normalize-text.json", both(not(hasWidthForm), not(changesForm)), "text", []Candidate{
		{Own, normalize, "own"},
	}},
	{"Unicode 规范形式", "normalize-text.json", both(not(hasWidthForm), changesForm), "text", []Candidate{
		{"golang.org/x/text unicode/norm", xtextNorm, "xtext-norm"},
	}},
	{"GB 18030 与 GBK 的解码", "decode-text.json", encodings("gb18030", "gbk"), "text", []Candidate{
		{Own, ownDecode, "own"},
		{"golang.org/x/text encoding", xtextDecode, "xtext-encoding"},
		{"axgle/mahonia", mahoniaDecode, "mahonia"},
	}},
	{"GB 18030 与 GBK 的编码", "encode-text.json", encodings("gb18030", "gbk"), "data", []Candidate{
		{Own, ownEncode, "own"},
		{"golang.org/x/text encoding", xtextEncode, "xtext-encoding"},
		{"axgle/mahonia", mahoniaEncode, "mahonia"},
	}},
	{"Big5、EUC-KR 与日文编码的解码", "decode-text.json", encodings(cjk...), "text", []Candidate{
		{Own, ownDecode, "own"},
		{"golang.org/x/text encoding", xtextDecode, "xtext-encoding"},
		{"axgle/mahonia", mahoniaDecode, "mahonia"},
	}},
	{"Big5、EUC-KR 与日文编码的编码", "encode-text.json", encodings(cjk...), "data", []Candidate{
		{Own, ownEncode, "own"},
		{"golang.org/x/text encoding", xtextEncode, "xtext-encoding"},
		{"axgle/mahonia", mahoniaEncode, "mahonia"},
	}},
	{"单字节编码、UTF-8 与 UTF-16", "decode-text.json", not(encodings(append(cjk, "gb18030", "gbk")...)), "text", []Candidate{
		{Own, ownDecode, "own"},
		{"golang.org/x/text encoding", xtextDecode, "xtext-encoding"},
	}},
	{"Unicode 排序与各语言的规则", "sort-texts.json", shortList, "order", sortCandidates},
	{"排序 1000 个值", "sort-texts.json", thousand, "order", sortCandidates},
	{"繁简转换", "convert-chinese.json", all, "text", []Candidate{
		{Own, ownChinese, "own"},
		{"longbridgeapp/opencc", longbridgeChinese, "longbridge-opencc"},
		{"liuzl/gocc", liuzlChinese, "liuzl-gocc"},
	}},
	{"汉字转拼音", "to-pinyin.json", all, "text", []Candidate{
		{Own, ownPinyin, "own"},
		{"mozillazg/go-pinyin", goPinyin, "go-pinyin"},
	}},
	{"平假名与片假名、假名转罗马字", "romanize.json", hasKana, "text", []Candidate{
		{Own, ownRomanize, "own"},
		{"goark/krconv", krconvRomanize, "krconv"},
		{"mochi-co/kana-tools", kanaToolsRomanize, "kana-tools"},
		{"gojp/kana", gojpRomanize, "gojp-kana"},
		{"yosida95/romaji", yosidaRomanize, "yosida95-romaji"},
	}},
	{"谚文转罗马字", "romanize.json", hasHangul, "text", []Candidate{
		{Own, ownRomanize, "own"},
	}},
	{"西里尔字母的拉丁转写", "romanize.json", hasCyrillic, "text", []Candidate{
		{Own, ownRomanize, "own"},
		{"mehanizm/iuliia-go", iuliiaRomanize, "iuliia-go"},
		{"essentialkaos/translit", translitRomanize, "translit"},
	}},
	{"日期的写法", "normalize-date.json", all, "date", []Candidate{
		{Own, ownDate, "own"},
		{"markusmobius/go-dateparser", goDateparser, "go-dateparser"},
		{"araddon/dateparse", araddonDateparse, "dateparse"},
	}},
	{"中文分词", "segment-words.json", both(isChinese, not(tagged)), "words", segmentCandidates},
	{"中文词性", "segment-words.json", both(isChinese, tagged), "words", segmentCandidates},
	{"日文分词", "segment-words.json", both(isJapanese, not(tagged)), "words", japaneseCandidates},
	{"日文词性", "segment-words.json", both(isJapanese, tagged), "words", japaneseCandidates},
	{"语言识别", "detect-language.json", allLanguages, "language", languageCandidates},
	{"私用区码位映射", "map-private-use.json", all, "text", []Candidate{
		{Own, func(c map[string]any, v string) string {
			return ops.MapPrivateUse(gen.PrivateUseRequestMappingGb18030, v).Text
		}, "own"},
	}},
}

func BenchPart(name string) string { return strings.ReplaceAll(name, " ", "_") }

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
