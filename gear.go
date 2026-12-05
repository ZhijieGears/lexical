package lexical

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"net/http"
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
	chinese          map[string]data.OpenCCConversion
	chineseMissing   error
	pinyin           *ops.Pinyin
	pinyinMissing    error
	collation        *ops.Collation
	collationMissing error
	dates            *ops.Dates
	datesMissing     error
	jieba            *ops.Jieba
	jiebaMissing     error
	ipadic           *ops.MeCab
	ipadicMissing    error
	lingua           *ops.LanguageID
	linguaMissing    error
}

var _ gen.Handler = (*Gear)(nil)

func load(s *datapack.Set, name string, missing *error, read func(*datapack.Pack) error) error {
	p, err := s.Get(name)
	switch {
	case errors.Is(err, datapack.ErrMissing):
		*missing = err
		return nil
	case err != nil:
		return err
	}
	return read(p)
}

func New(dataDir string) (*Gear, error) {
	s, err := datapack.Load(dataDir, Manifest)
	if err != nil {
		return nil, err
	}
	g := &Gear{}
	if err := load(s, "opencc", &g.chineseMissing, func(p *datapack.Pack) (err error) {
		g.chinese, err = data.OpenCCConverters(p)
		return err
	}); err != nil {
		return nil, err
	}
	if err := load(s, "pinyin", &g.pinyinMissing, func(p *datapack.Pack) error {
		g.pinyin = data.PinyinOf(p)
		return nil
	}); err != nil {
		return nil, err
	}
	if err := load(s, "collation", &g.collationMissing, func(p *datapack.Pack) (err error) {
		g.collation, err = data.CollationOf(p)
		return err
	}); err != nil {
		return nil, err
	}
	if err := load(s, "jieba", &g.jiebaMissing, func(p *datapack.Pack) (err error) {
		g.jieba, err = data.JiebaOf(p)
		return err
	}); err != nil {
		return nil, err
	}
	if err := load(s, "ipadic", &g.ipadicMissing, func(p *datapack.Pack) (err error) {
		g.ipadic, err = data.MeCabOf(p)
		return err
	}); err != nil {
		return nil, err
	}
	if err := load(s, "lingua", &g.linguaMissing, func(p *datapack.Pack) (err error) {
		g.lingua, err = data.LanguageIDOf(p)
		return err
	}); err != nil {
		return nil, err
	}
	if err := load(s, "dates", &g.datesMissing, func(p *datapack.Pack) error {
		g.dates = data.DatesOf(p)
		return nil
	}); err != nil {
		return nil, err
	}
	return g, nil
}

func Open(dataDir string) (http.Handler, error) {
	g, err := New(dataDir)
	if err != nil {
		return nil, err
	}
	return Handler(g)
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
	if g.collationMissing != nil {
		return nil, g.collationMissing
	}
	r, err := g.collation.Sort(ops.SortOptions{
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
	if g.chineseMissing != nil {
		return nil, g.chineseMissing
	}
	conv, ok := g.chinese[string(req.Conversion)]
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
	if g.pinyinMissing != nil {
		return nil, g.pinyinMissing
	}
	o := ops.PinyinOptions{Style: req.Style.Or(gen.PinyinRequestStyleMarks), Separator: req.Separator.Or(" ")}
	return &gen.ToPinyinOK{Results: each(req.Values, func(v string) gen.PinyinResult { return g.pinyin.Convert(o, v) })}, nil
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
	if g.datesMissing != nil {
		return nil, g.datesMissing
	}
	o := ops.DateOptions{Language: req.Language, Reference: req.Reference.Or(time.Now().UTC())}
	return &gen.NormalizeDateOK{Results: each(req.Values, func(v string) gen.DateResult { return g.dates.Normalize(o, v) })}, nil
}

func (g *Gear) SegmentWords(_ context.Context, req *gen.SegmentRequest) (*gen.SegmentWordsOK, error) {
	var seg func(string, bool) []ops.Word
	switch ops.SegmentLanguage(req.Language) {
	case "zh":
		if g.jiebaMissing != nil {
			return nil, g.jiebaMissing
		}
		seg = g.jieba.Cut
	case "ja":
		if g.ipadicMissing != nil {
			return nil, g.ipadicMissing
		}
		seg = g.ipadic.Cut
	}
	tags := req.PartOfSpeech.Or(false)
	return &gen.SegmentWordsOK{Results: each(req.Values, func(v string) gen.SegmentResult { return ops.SegmentWith(seg, tags, v) })}, nil
}

func (g *Gear) DetectLanguage(_ context.Context, req *gen.DetectLanguageRequest) (*gen.DetectLanguageOK, error) {
	if g.linguaMissing != nil {
		return nil, g.linguaMissing
	}
	among := ops.LanguagesOf(req.Languages)
	return &gen.DetectLanguageOK{Results: each(req.Values, func(v string) gen.DetectLanguageResult { return g.lingua.Result(among, v) })}, nil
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
