package data

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/lexical/ops"
)

// lingua-go v1.4.0 (https://github.com/pemistahl/lingua-go, Apache-2.0): language-models/<ISO 639-1>/ holds one
// zip per n-gram length, each a protocol buffer SerializableLanguageModel (serialization/model.proto) whose
// ngram_sets (field 4) pair a probability (field 1, double) with the n-grams that have it (field 2, strings).
const linguaTag = "v1.4.0"

var linguaOrders = []string{"unigrams", "bigrams", "trigrams", "quadrigrams"}

// linguaUnigramsOnly are the languages lingua-go v1.4.0 has only a unigram model for: those its rules recognise
// by script (https://github.com/pemistahl/lingua-go/tree/v1.4.0/language-models).
var linguaUnigramsOnly = []string{"bn", "el", "gu", "he", "hy", "ja", "ka", "ko", "pa", "ta", "te", "zh"}

func linguaFiles(code string) []string {
	if slices.Contains(linguaUnigramsOnly, code) {
		return linguaOrders[:1]
	}
	return linguaOrders
}

const linguaAttribution = "lingua-go " + linguaTag + " language models, Copyright Peter M. Stahl, licensed under the Apache License 2.0, whose text is included in the package (https://github.com/pemistahl/lingua-go)"

// linguaPackages split the models by language, lingua-lang-<ISO 639-1> (launchpad docs/platform/gears.md section
// 3.3: language identification models over 8 MB): a project installs the languages it tells apart.
func linguaPackages() build.Recipe {
	r := build.Recipe{
		Snapshot: true,
		Sources: func(time.Time) map[string]string {
			base := "https://raw.githubusercontent.com/pemistahl/lingua-go/" + linguaTag + "/"
			out := map[string]string{"LICENSE": base + "LICENSE"}
			for _, l := range ops.LinguaLanguages {
				for _, o := range linguaFiles(l.Code) {
					out[l.Code+"-"+o+".pb.bin.zip"] = base + "language-models/" + l.Code + "/" + o + ".pb.bin.zip"
				}
			}
			return out
		},
	}
	for _, l := range ops.LinguaLanguages {
		r.Units = append(r.Units, datapack.LangUnit+l.Code)
	}
	r.Unit = func(unit string) build.Package {
		code := strings.TrimPrefix(unit, datapack.LangUnit)
		files := []string{"LICENSE"}
		for _, o := range linguaFiles(code) {
			files = append(files, code+"-"+o+".pb.bin.zip")
		}
		return build.Package{
			License: "Apache-2.0", Attribution: linguaAttribution, Files: files,
			Build: func(sources *os.Root, _ []datapack.Source) (datapack.Meta, []datapack.Row, error) {
				return buildLingua(sources, code)
			},
		}
	}
	return r
}

var errProtobuf = errors.New("lingua model: malformed protocol buffer")

// protoFields walks the fields of a protocol buffer message (https://protobuf.dev/programming-guides/encoding/):
// varints, 64-bit values and length-delimited bytes, the wire types the models use.
func protoFields(b []byte, each func(field int, wire int, v uint64, data []byte) error) error {
	for len(b) > 0 {
		key, n := binary.Uvarint(b)
		if n <= 0 {
			return errProtobuf
		}
		b = b[n:]
		field, wire := int(key>>3), int(key&7)
		switch wire {
		case 0:
			v, n := binary.Uvarint(b)
			if n <= 0 {
				return errProtobuf
			}
			b = b[n:]
			if err := each(field, wire, v, nil); err != nil {
				return err
			}
		case 1:
			if len(b) < 8 {
				return errProtobuf
			}
			if err := each(field, wire, binary.LittleEndian.Uint64(b), nil); err != nil {
				return err
			}
			b = b[8:]
		case 2:
			size, n := binary.Uvarint(b)
			if n <= 0 || size > uint64(len(b)-n) { //nolint:gosec // len(b)-n is not negative
				return errProtobuf
			}
			if err := each(field, wire, 0, b[n:n+int(size)]); err != nil { //nolint:gosec // checked against len(b)
				return err
			}
			b = b[n+int(size):] //nolint:gosec // checked against len(b)
		default:
			return errProtobuf
		}
	}
	return nil
}

type ngramSet struct {
	p      float64
	ngrams []string
}

func linguaModel(b []byte, order int) ([]ngramSet, error) {
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return nil, err
	}
	if len(z.File) != 1 {
		return nil, fmt.Errorf("%w: %d files in the zip", errProtobuf, len(z.File))
	}
	f, err := z.File[0].Open()
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	m, err := io.ReadAll(io.LimitReader(f, 1<<28))
	if err != nil {
		return nil, err
	}
	var sets []ngramSet
	err = protoFields(m, func(field, wire int, _ uint64, data []byte) error {
		if field != 4 || wire != 2 {
			return nil
		}
		var s ngramSet
		err := protoFields(data, func(field, wire int, v uint64, data []byte) error {
			switch {
			case field == 1 && wire == 1:
				s.p = math.Float64frombits(v)
			case field == 2 && wire == 2:
				if !utf8.Valid(data) || utf8.RuneCount(data) != order || bytes.ContainsAny(data, " \t\n") {
					return fmt.Errorf("%w: n-gram %q in the %d-gram model", errProtobuf, data, order)
				}
				s.ngrams = append(s.ngrams, string(data))
			}
			return nil
		})
		sets = append(sets, s)
		return err
	})
	return sets, err
}

// buildLingua writes one language's models: its probabilities, one per line, and its n-grams in byte order, each
// with the line of its probability.
func buildLingua(sources *os.Root, code string) (datapack.Meta, []datapack.Row, error) {
	fail := func(err error) (datapack.Meta, []datapack.Row, error) { return datapack.Meta{}, nil, err }
	license, err := sources.ReadFile("LICENSE")
	if err != nil {
		return fail(err)
	}
	model := map[string]float64{}
	probabilities := map[float64]int{}
	for i, o := range linguaFiles(code) {
		b, err := sources.ReadFile(code + "-" + o + ".pb.bin.zip")
		if err != nil {
			return fail(err)
		}
		sets, err := linguaModel(b, i+1)
		if err != nil {
			return fail(fmt.Errorf("%s %s: %w", code, o, err))
		}
		// lingua-go 1.4.0 loads the sets into one map in file order, so a later set wins for an n-gram.
		for _, s := range sets {
			if !(s.p > 0 && s.p <= 1) {
				return fail(fmt.Errorf("%s %s: %w: probability %v", code, o, errProtobuf, s.p))
			}
			for _, g := range s.ngrams {
				model[g] = s.p
				probabilities[s.p] = 0
			}
		}
	}
	ps := slices.Sorted(maps.Keys(probabilities))
	var probText strings.Builder
	for i, p := range ps {
		probabilities[p] = i
		probText.WriteString(strconv.FormatFloat(p, 'g', -1, 64))
		probText.WriteByte('\n')
	}
	var ngramText strings.Builder
	for _, g := range slices.Sorted(maps.Keys(model)) {
		ngramText.WriteString(g + " " + strconv.Itoa(probabilities[model[g]]) + "\n")
	}
	row := func(kind, value string) datapack.Row {
		return datapack.Row{From: datapack.OpenFrom, To: datapack.OpenTo, Values: map[string]string{"kind": kind, "value": value}}
	}
	rows := []datapack.Row{row("license", string(license))}
	// Rows of about 1 MiB, so that loading copies the package out one piece at a time.
	for _, part := range []struct{ kind, text string }{{"probabilities", probText.String()}, {"ngrams", ngramText.String()}} {
		text := part.text
		for text != "" {
			cut := min(len(text), 1<<20)
			if i := strings.IndexByte(text[cut-1:], '\n'); i >= 0 {
				cut += i
			}
			rows = append(rows, row(part.kind, text[:cut]))
			text = text[cut:]
		}
	}
	return datapack.Meta{Columns: []string{"kind", "value"}, Keys: map[string][]string{}}, rows, nil
}

// LanguageIDOf merges the models of the installed languages, packs by ISO 639-1 code, into one detector.
func LanguageIDOf(packs map[string]*datapack.Pack) (*ops.LanguageID, error) {
	var models []ops.LanguageModel
	for _, code := range slices.Sorted(maps.Keys(packs)) {
		p := packs[code]
		models = append(models, ops.LanguageModel{Code: code, Rows: func(each func(kind, value string) error) error {
			for r := range p.Rows() {
				if err := each(p.Value(r, "kind"), p.Value(r, "value")); err != nil {
					return err
				}
			}
			return nil
		}})
	}
	return ops.NewLanguageID(models)
}
