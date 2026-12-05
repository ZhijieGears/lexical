package lexical

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	gearkit "github.com/ZhijieGears/gearkit/go"
	"github.com/ZhijieGears/gearkit/go/datapack"

	"github.com/ZhijieGears/lexical/data"
	"github.com/ZhijieGears/lexical/gen"
	"github.com/ZhijieGears/lexical/ops"
)

//go:embed gear.yaml
var Manifest []byte

type Gear struct {
	chinese   func() (loaded[map[string]data.OpenCCConversion], error)
	pinyin    func() (loaded[*ops.Pinyin], error)
	collation map[string]func() (loaded[*ops.Collation], error)
	dates     map[string]func() (loaded[*ops.Dates], error)
	jieba     func() (loaded[*ops.Jieba], error)
	ipadic    func() (loaded[*ops.MeCab], error)
	lingua    func() (loaded[*ops.LanguageID], error)
}

var _ gen.Handler = (*Gear)(nil)

type loaded[T any] struct {
	v       T
	missing error
}

// packUnit registers the unit that builds a data package's derived structure under the package's name, so that
// loading it opens the package (gearkit v0.4.2, Units). The structure carries datapack.ErrMissing when the package,
// or one it is built on, is not installed: an operation that needs it answers gear.data_missing, the others work
// (launchpad docs/platform/gears.md section 3.3).
func packUnit[T any](units *gearkit.Units, s *datapack.Set, name string, read func(*datapack.Pack) (T, error)) func() (loaded[T], error) {
	return gearkit.Unit(units, name, func() (loaded[T], error) {
		var v T
		p, err := s.Get(name)
		if err == nil {
			v, err = read(p)
		}
		if errors.Is(err, datapack.ErrMissing) {
			return loaded[T]{missing: err}, nil
		}
		return loaded[T]{v: v}, err
	})
}

// langUnits registers the units of a table split by language (launchpad docs/platform/gears.md section 3.3): under
// "" the one built from <table>-common alone, under each language of the manifest the one built from
// <table>-lang-<language> on top of it.
func langUnits[T any](units *gearkit.Units, s *datapack.Set, m datapack.Manifest, table string,
	common func(*datapack.Pack) (T, error), lang func(common T, p *datapack.Pack) (T, error),
) map[string]func() (loaded[T], error) {
	out := map[string]func() (loaded[T], error){"": packUnit(units, s, datapack.CommonPackage(table), common)}
	for _, d := range m.Data {
		l, ok := strings.CutPrefix(d.Name, datapack.LangPackage(table, ""))
		if !ok {
			continue
		}
		out[l] = packUnit(units, s, d.Name, func(p *datapack.Pack) (T, error) {
			c, err := use(out[""])
			if err != nil {
				return c, err
			}
			return lang(c, p)
		})
	}
	return out
}

// byLanguage gives the structure for a language tag: its language's, or the common one for a language the table has
// no package for (the root locale, UTS #35 part 1, section 4.1.3).
func byLanguage[T any](units map[string]func() (loaded[T], error), tag string) (T, error) {
	u, ok := units[ops.Language(tag)]
	if !ok {
		u = units[""]
	}
	return use(u)
}

func use[T any](unit func() (loaded[T], error)) (T, error) {
	l, err := unit()
	if err == nil {
		err = l.missing
	}
	return l.v, err
}

func Open(dataDir string, c gearkit.Config) (http.Handler, error) {
	g, _, err := New(dataDir, c)
	if err != nil {
		return nil, err
	}
	return Handler(g)
}

func New(dataDir string, c gearkit.Config) (*Gear, *gearkit.Units, error) {
	units := gearkit.NewUnits(c)
	s, err := units.Data(dataDir, Manifest)
	if err != nil {
		return nil, nil, err
	}
	m, err := datapack.ParseManifest(Manifest)
	if err != nil {
		return nil, nil, err
	}
	commonPack := func(table string) (*datapack.Pack, error) { return s.Get(datapack.CommonPackage(table)) }
	g := &Gear{
		chinese: packUnit(units, s, datapack.LangPackage("opencc", "zh"), data.OpenCCConverters),
		pinyin: packUnit(units, s, datapack.LangPackage("pinyin", "zh"), func(p *datapack.Pack) (*ops.Pinyin, error) {
			return data.PinyinOf(p), nil
		}),
		collation: langUnits(units, s, m, "collation", func(p *datapack.Pack) (*ops.Collation, error) { return data.CollationOf(p) },
			func(c *ops.Collation, p *datapack.Pack) (*ops.Collation, error) { return data.CollationWith(c, p) }),
		dates: langUnits(units, s, m, "dates", func(p *datapack.Pack) (*ops.Dates, error) { return data.DatesOf(p), nil },
			func(_ *ops.Dates, p *datapack.Pack) (*ops.Dates, error) {
				common, err := commonPack("dates")
				if err != nil {
					return nil, err
				}
				return data.DatesOf(common, p), nil
			}),
		jieba:  packUnit(units, s, datapack.LangPackage("jieba", "zh"), data.JiebaOf),
		ipadic: packUnit(units, s, datapack.LangPackage("ipadic", "ja"), data.MeCabOf),
		lingua: packUnit(units, s, "lingua", data.LanguageIDOf),
	}
	for _, u := range ops.Units() {
		gearkit.Unit(units, u.Name, func() (struct{}, error) {
			u.Load()
			return struct{}{}, nil
		})
	}
	if err := units.Start(); err != nil {
		return nil, nil, err
	}
	return g, units, nil
}

func each[V, R any](values []V, f func(V) R) []R {
	out := make([]R, len(values))
	for i, v := range values {
		out[i] = f(v)
	}
	return out
}

func (g *Gear) NormalizeText(_ context.Context, req *gen.NormalizeRequest) (*gen.NormalizeTextOK, error) {
	o := ops.NormalizeOptions{
		Width:      req.Width.Or(gen.NormalizeRequestWidthStandard),
		Digits:     req.Digits.Or(true),
		Whitespace: req.Whitespace.Or(true),
		Form:       req.Form.Or(gen.NormalizeRequestFormNFC),
	}
	return &gen.NormalizeTextOK{Results: each(req.Values, func(v string) gen.TextResult { return ops.Normalize(o, v) })}, nil
}

func (g *Gear) DecodeText(_ context.Context, req *gen.DecodeRequest) (*gen.DecodeTextOK, error) {
	return &gen.DecodeTextOK{Results: each(req.Values, func(v []byte) gen.DecodeResult { return ops.Decode(req.Encoding, v) })}, nil
}

func (g *Gear) EncodeText(_ context.Context, req *gen.EncodeRequest) (*gen.EncodeTextOK, error) {
	return &gen.EncodeTextOK{Results: each(req.Values, func(v string) gen.EncodeResult { return ops.Encode(req.Encoding, v) })}, nil
}

func (g *Gear) MapPrivateUse(_ context.Context, req *gen.PrivateUseRequest) (*gen.MapPrivateUseOK, error) {
	return &gen.MapPrivateUseOK{Results: each(req.Values, func(v string) gen.PrivateUseResult {
		return ops.MapPrivateUse(req.Mapping, v)
	})}, nil
}

func (g *Gear) SortTexts(_ context.Context, req *gen.SortRequest) (*gen.SortResult, error) {
	collation, err := byLanguage(g.collation, req.Language)
	if err != nil {
		return nil, err
	}
	r, err := collation.Sort(ops.SortOptions{
		Language: req.Language,
		Numeric:  req.Numeric.Or(false),
		Strength: req.Strength.Or(gen.SortRequestStrengthTertiary),
	}, req.Values)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (g *Gear) ConvertChinese(_ context.Context, req *gen.ConvertChineseRequest) (*gen.ConvertChineseOK, error) {
	chinese, err := use(g.chinese)
	if err != nil {
		return nil, err
	}
	conv, ok := chinese[string(req.Conversion)]
	if !ok {
		return nil, fmt.Errorf("the opencc data package has no conversion %s", req.Conversion)
	}
	c := conv.Full
	if req.FontSafe.Or(false) {
		c = conv.FontSafe
	}
	return &gen.ConvertChineseOK{Results: each(req.Values, func(v string) gen.TextResult { return gen.TextResult{Text: c.Convert(v)} })}, nil
}

func (g *Gear) ToPinyin(_ context.Context, req *gen.PinyinRequest) (*gen.ToPinyinOK, error) {
	pinyin, err := use(g.pinyin)
	if err != nil {
		return nil, err
	}
	o := ops.PinyinOptions{Style: req.Style.Or(gen.PinyinRequestStyleMarks), Separator: req.Separator.Or(" ")}
	return &gen.ToPinyinOK{Results: each(req.Values, func(v string) gen.PinyinResult { return pinyin.Convert(o, v) })}, nil
}

func (g *Gear) Romanize(_ context.Context, req *gen.RomanizeRequest) (*gen.RomanizeOK, error) {
	o := ops.RomanizeOptions{
		Japanese: req.Japanese.Or(gen.RomanizeRequestJapaneseHepburn),
		Korean:   req.Korean.Or(gen.RomanizeRequestKoreanRevised),
		Cyrillic: req.Cyrillic.Or(gen.RomanizeRequestCyrillicIso9),
	}
	return &gen.RomanizeOK{Results: each(req.Values, func(v string) gen.TextResult { return ops.Romanize(o, v) })}, nil
}

func (g *Gear) ConvertKana(_ context.Context, req *gen.ConvertKanaRequest) (*gen.ConvertKanaOK, error) {
	return &gen.ConvertKanaOK{Results: each(req.Values, func(v string) gen.TextResult { return ops.ConvertKana(req.To, v) })}, nil
}

func (g *Gear) NormalizeDate(_ context.Context, req *gen.DateRequest) (*gen.NormalizeDateOK, error) {
	dates, err := byLanguage(g.dates, req.Language)
	if err != nil {
		return nil, err
	}
	o := ops.DateOptions{Language: req.Language, Reference: req.Reference.Or(time.Now().UTC())}
	return &gen.NormalizeDateOK{Results: each(req.Values, func(v string) gen.DateResult { return dates.Normalize(o, v) })}, nil
}

func (g *Gear) SegmentWords(_ context.Context, req *gen.SegmentRequest) (*gen.SegmentWordsOK, error) {
	var seg func(string, bool) []ops.Word
	switch ops.SegmentLanguage(req.Language) {
	case "zh":
		jieba, err := use(g.jieba)
		if err != nil {
			return nil, err
		}
		seg = jieba.Cut
	case "ja":
		ipadic, err := use(g.ipadic)
		if err != nil {
			return nil, err
		}
		seg = ipadic.Cut
	}
	tags := req.PartOfSpeech.Or(false)
	return &gen.SegmentWordsOK{Results: each(req.Values, func(v string) gen.SegmentResult { return ops.SegmentWith(seg, tags, v) })}, nil
}

func (g *Gear) DetectLanguage(_ context.Context, req *gen.DetectLanguageRequest) (*gen.DetectLanguageOK, error) {
	lingua, err := use(g.lingua)
	if err != nil {
		return nil, err
	}
	among := ops.LanguagesOf(req.Languages)
	return &gen.DetectLanguageOK{Results: each(req.Values, func(v string) gen.DetectLanguageResult { return lingua.Result(among, v) })}, nil
}

func (g *Gear) NewError(ctx context.Context, err error) *gen.ProblemStatusCode {
	p := gearkit.ProblemFor(ctx, err)
	return &gen.ProblemStatusCode{StatusCode: p.Status, Response: gen.Problem{
		Type: "about:blank", Status: p.Status, Code: p.Code, Retryable: p.Retryable,
		Detail: gen.NewOptString(p.Detail),
	}}
}

var ErrNoOperations = errors.New("contract/openapi.yaml has no operations yet")

func Handler(g *Gear) (http.Handler, error) {
	srv, err := gen.NewServer(g,
		gen.WithErrorHandler(gearkit.ErrorHandler),
		gen.WithNotFound(gearkit.NotFound),
		gen.WithMethodNotAllowed(gearkit.MethodNotAllowed),
	)
	if err != nil {
		return nil, err
	}
	// ogen v1.27.0 generates no router, so no ServeHTTP, for a contract without operations.
	h, ok := any(srv).(http.Handler)
	if !ok {
		return nil, ErrNoOperations
	}
	return h, nil
}
