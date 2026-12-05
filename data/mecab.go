package data

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"
	"golang.org/x/text/encoding/japanese"

	"github.com/ZhijieGears/lexical/ops"
)

// mecab-ipadic 2.7.0-20070801 (https://taku910.github.io/mecab/), in EUC-JP: the word lists *.csv
// (surface, left id, right id, cost, features), the connection costs matrix.def, the character classes
// char.def and the entries for unknown words unk.def.
const ipadicVersion = "2.7.0-20070801"

var ipadicPackage = build.Recipe{
	License:     "LicenseRef-IPADIC",
	Attribution: "mecab-ipadic " + ipadicVersion + ", Copyright Nara Institute of Science and Technology (NAIST), with entries from ICOT Free Software; distributed under the IPADIC license, whose NO WARRANTY section is included in the package (https://github.com/taku910/mecab/blob/master/mecab-ipadic/COPYING)",
	Snapshot:    true,
	Sources: func(time.Time) map[string]string {
		return map[string]string{
			"mecab-ipadic.tar.gz": "https://deb.debian.org/debian/pool/main/m/mecab-ipadic/mecab-ipadic_" + ipadicVersion + "+main.orig.tar.gz",
		}
	},
	Build: buildIPADIC,
}

func buildIPADIC(sources *os.Root, _ []datapack.Source) (datapack.Meta, []datapack.Row, error) {
	files, err := tgzFiles(sources, "mecab-ipadic.tar.gz", func(name string) bool {
		base := path.Base(name)
		return strings.HasSuffix(base, ".csv") || slices.Contains([]string{"matrix.def", "char.def", "unk.def", "COPYING"}, base)
	})
	if err != nil {
		return datapack.Meta{}, nil, err
	}
	text := map[string]string{}
	for name, b := range files {
		u, err := decodeEUCJP(b)
		if err != nil {
			return datapack.Meta{}, nil, fmt.Errorf("%s: %w", name, err)
		}
		text[path.Base(name)] = u
	}
	return buildMeCab(text, ipadicFileOrder)
}

// ipadicFileOrder is the order mecab-dict-index read the word lists in when the ipadic 1.0.0 Python package
// (https://pypi.org/project/ipadic/1.0.0/) was built: the order of the directory, which decides between words of
// the same surface and the same cost. Recovered from that package's sys.dic.
var ipadicFileOrder = []string{
	"Adj.csv", "Noun.adjv.csv", "Noun.csv", "Noun.demonst.csv", "Noun.org.csv", "Suffix.csv", "Noun.adverbal.csv",
	"Verb.csv", "Interjection.csv", "Noun.others.csv", "Noun.nai.csv", "Conjunction.csv", "Postp.csv",
	"Noun.name.csv", "Postp-col.csv", "Others.csv", "Adverb.csv", "Filler.csv", "Noun.place.csv", "Adnominal.csv",
	"Noun.proper.csv", "Noun.verbal.csv", "Prefix.csv", "Noun.number.csv", "Auxil.csv", "Symbol.csv",
}

// jisX0208 holds the characters EUC-JP decoders disagree on: the WHATWG decoder of golang.org/x/text gives the
// Windows forms (～ － ∥ ￠ ￡ ￢), the iconv of glibc 2.39 that MeCab dictionaries are built with gives the
// JIS X 0208 mapping (https://www.unicode.org/Public/MAPPINGS/OBSOLETE/EASTASIA/JIS/JIS0208.TXT).
func jisX0208(lead, trail byte) (rune, bool) {
	switch [2]byte{lead, trail} {
	case [2]byte{0xA1, 0xC1}:
		return '\u301C', true
	case [2]byte{0xA1, 0xC2}:
		return '\u2016', true
	case [2]byte{0xA1, 0xDD}:
		return '\u2212', true
	case [2]byte{0xA1, 0xF1}:
		return '\u00A2', true
	case [2]byte{0xA1, 0xF2}:
		return '\u00A3', true
	case [2]byte{0xA2, 0xCC}:
		return '\u00AC', true
	}
	return 0, false
}

func decodeEUCJP(b []byte) (string, error) {
	var out strings.Builder
	dec := japanese.EUCJP.NewDecoder()
	from := 0
	flush := func(to int) error {
		u, err := dec.Bytes(b[from:to])
		out.Write(u)
		return err
	}
	for i := 0; i < len(b); {
		n := 2
		switch {
		case b[i] < 0x80:
			n = 1
		case b[i] == 0x8F:
			n = 3
		}
		if n == 2 && i+1 < len(b) {
			if r, ok := jisX0208(b[i], b[i+1]); ok {
				if err := flush(i); err != nil {
					return "", err
				}
				out.WriteRune(r)
				from = i + 2
			}
		}
		i += n
	}
	if err := flush(len(b)); err != nil {
		return "", err
	}
	return out.String(), nil
}

// buildMeCab reads a MeCab dictionary source as mecab-dict-index of MeCab 0.996 does
// (https://github.com/taku910/mecab/blob/master/mecab/src/dictionary.cpp, char_property.cpp): the words of the
// *.csv files in the given order and line order, which is the order MeCab keeps for words with the same surface.
func buildMeCab(files map[string]string, csvs []string) (datapack.Meta, []datapack.Row, error) {
	fail := func(err error) (datapack.Meta, []datapack.Row, error) { return datapack.Meta{}, nil, err }
	var rows []datapack.Row
	row := func(kind, key, value string) {
		rows = append(rows, datapack.Row{From: datapack.OpenFrom, To: datapack.OpenTo, Values: map[string]string{
			"kind": kind, "key": key, "value": value,
		}})
	}
	lines := func(s string) []string {
		var out []string
		for l := range strings.Lines(s) {
			if l = strings.TrimRight(l, "\r\n"); l != "" {
				out = append(out, l)
			}
		}
		return out
	}
	entry := func(file string, line string) (string, string, error) {
		f := strings.SplitN(line, ",", 5)
		if len(f) != 5 {
			return "", "", fmt.Errorf("%s: %q has fewer than five fields", file, line)
		}
		for _, n := range f[1:4] {
			if _, err := strconv.ParseInt(n, 10, 16); err != nil {
				return "", "", fmt.Errorf("%s: %q: %w", file, line, err)
			}
		}
		return f[0], f[1] + " " + f[2] + " " + f[3] + " " + f[4], nil
	}
	for name := range files {
		if strings.HasSuffix(name, ".csv") && !slices.Contains(csvs, name) {
			return fail(fmt.Errorf("%s is not in the file order", name))
		}
	}
	words := map[string][]string{}
	for _, name := range csvs {
		text, ok := files[name]
		if !ok {
			return fail(fmt.Errorf("%s is missing", name))
		}
		for _, l := range lines(text) {
			k, v, err := entry(name, l)
			if err != nil {
				return fail(err)
			}
			words[k] = append(words[k], v)
		}
	}
	if len(words) == 0 {
		return fail(fmt.Errorf("no words"))
	}
	for _, k := range slices.Sorted(maps.Keys(words)) {
		row("word", k, strings.Join(words[k], "\n"))
	}
	unk := map[string][]string{}
	for _, l := range lines(files["unk.def"]) {
		k, v, err := entry("unk.def", l)
		if err != nil {
			return fail(err)
		}
		unk[k] = append(unk[k], v)
	}
	for _, k := range slices.Sorted(maps.Keys(unk)) {
		row("unk", k, strings.Join(unk[k], "\n"))
	}
	// char.def of MeCab 0.996: categories "NAME invoke group length", then ranges "0xLOW..0xHIGH NAME...".
	category := map[string]bool{}
	nCategories := 0
	var ranges [][2]string
	for _, l := range lines(files["char.def"]) {
		if l[0] == '#' {
			continue
		}
		if i := strings.IndexByte(l, '#'); i >= 0 {
			l = l[:i]
		}
		f := strings.Fields(l)
		if len(f) == 0 {
			continue
		}
		if !strings.HasPrefix(f[0], "0x") {
			if len(f) < 4 {
				return fail(fmt.Errorf("char.def: %q", l))
			}
			row("category", f[0], fmt.Sprintf("%d %s %s %s", nCategories, f[1], f[2], f[3]))
			category[f[0]] = true
			nCategories++
			continue
		}
		for _, c := range f[1:] {
			if !category[c] {
				return fail(fmt.Errorf("char.def: undefined category %q", c))
			}
		}
		lo, hi, ok := strings.Cut(f[0], "..")
		if !ok {
			hi = lo
		}
		ranges = append(ranges, [2]string{lo + " " + hi, strings.Join(f[1:], " ")})
	}
	if !category["DEFAULT"] || !category["SPACE"] {
		return fail(fmt.Errorf("char.def: DEFAULT or SPACE is missing"))
	}
	for i, r := range ranges {
		row("chars", fmt.Sprintf("%05d", i), r[0]+" "+r[1])
	}
	m := lines(files["matrix.def"])
	if len(m) == 0 {
		return fail(fmt.Errorf("matrix.def is empty"))
	}
	size := strings.Fields(m[0])
	if len(size) != 2 {
		return fail(fmt.Errorf("matrix.def: %q", m[0]))
	}
	ls, err1 := strconv.Atoi(size[0])
	rs, err2 := strconv.Atoi(size[1])
	if err1 != nil || err2 != nil || ls <= 0 || rs <= 0 || len(m)-1 != ls*rs {
		return fail(fmt.Errorf("matrix.def: %q and %d lines", m[0], len(m)-1))
	}
	cost := make([]string, ls*rs)
	for _, l := range m[1:] {
		f := strings.Fields(l)
		if len(f) != 3 {
			return fail(fmt.Errorf("matrix.def: %q", l))
		}
		a, err1 := strconv.Atoi(f[0])
		b, err2 := strconv.Atoi(f[1])
		_, err3 := strconv.ParseInt(f[2], 10, 16)
		if err1 != nil || err2 != nil || err3 != nil || a < 0 || a >= ls || b < 0 || b >= rs {
			return fail(fmt.Errorf("matrix.def: %q", l))
		}
		cost[a+ls*b] = f[2]
	}
	row("matrix-size", "", size[0]+" "+size[1])
	var b bytes.Buffer
	for r := range rs {
		b.Reset()
		b.WriteString(strings.Join(cost[r*ls:(r+1)*ls], " "))
		row("matrix", fmt.Sprintf("%05d", r), b.String())
	}
	if c, ok := files["COPYING"]; ok {
		row("license", "", c)
	}
	return datapack.Meta{Columns: []string{"kind", "key", "value"}, Keys: map[string][]string{}}, rows, nil
}

func MeCabOf(p *datapack.Pack) (*ops.MeCab, error) {
	return ops.NewMeCab(func(each func(kind, key, value string) error) error {
		for r := range p.Rows() {
			if err := each(p.Value(r, "kind"), p.Value(r, "key"), p.Value(r, "value")); err != nil {
				return err
			}
		}
		return nil
	})
}
