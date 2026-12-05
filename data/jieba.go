package data

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/ZhijieGears/gearkit/go/datapack"
	"github.com/ZhijieGears/gearkit/go/datapack/build"

	"github.com/ZhijieGears/lexical/ops"
)

// jieba v0.42.1 (https://github.com/fxsjy/jieba, MIT): dict.txt lists "word frequency tag"; finalseg holds the
// hidden Markov model for words the dictionary lacks (states B, M, E, S) and posseg the one that also tags them
// (states pairs like ('B', 'n')), as Python literals assigned to P.
const jiebaTag = "v0.42.1"

var jiebaFiles = []string{
	"dict.txt",
	"finalseg/prob_start.py", "finalseg/prob_trans.py", "finalseg/prob_emit.py",
	"posseg/prob_start.py", "posseg/prob_trans.py", "posseg/prob_emit.py", "posseg/char_state_tab.py",
}

var jiebaPackage = build.Recipe{
	License:     "MIT",
	Attribution: "jieba " + jiebaTag + ", Copyright Sun Junyi, licensed under the MIT License (https://github.com/fxsjy/jieba)",
	Snapshot:    true,
	Sources: func(time.Time) map[string]string {
		out := map[string]string{}
		for _, f := range jiebaFiles {
			out[strings.ReplaceAll(f, "/", "-")] = "https://raw.githubusercontent.com/fxsjy/jieba/" + jiebaTag + "/jieba/" + f
		}
		return out
	},
	Build: buildJieba,
}

func pyStr(v pyValue) (string, error) {
	if v.str == nil {
		return "", errors.New("not a string")
	}
	return *v.str, nil
}

func pyState(v pyValue) (string, error) {
	if v.str != nil {
		return *v.str, nil
	}
	if v.dict || len(v.items) != 2 || v.items[0].str == nil || v.items[1].str == nil {
		return "", errors.New("not a state")
	}
	return *v.items[0].str + "," + *v.items[1].str, nil
}

func pyFloat(v pyValue) (string, error) {
	if v.num == nil {
		return "", errors.New("not a number")
	}
	return strconv.FormatFloat(*v.num, 'g', -1, 64), nil
}

func buildJieba(sources *os.Root, _ []datapack.Source) (datapack.Meta, []datapack.Row, error) {
	fail := func(err error) (datapack.Meta, []datapack.Row, error) { return datapack.Meta{}, nil, err }
	var rows []datapack.Row
	row := func(kind, key, value string) {
		rows = append(rows, datapack.Row{From: datapack.OpenFrom, To: datapack.OpenTo, Values: map[string]string{
			"kind": kind, "key": key, "value": value,
		}})
	}
	dict, err := sources.ReadFile("dict.txt")
	if err != nil {
		return fail(err)
	}
	for i, line := range strings.Split(strings.TrimRight(string(dict), "\n"), "\n") {
		f := strings.Split(line, " ")
		if len(f) != 3 {
			return fail(fmt.Errorf("dict.txt line %d: not word, frequency and tag", i+1))
		}
		if _, err := strconv.ParseUint(f[1], 10, 32); err != nil {
			return fail(fmt.Errorf("dict.txt line %d: frequency %q", i+1, f[1]))
		}
		row("word", f[0], f[1]+" "+f[2])
	}
	for _, file := range jiebaFiles[1:] {
		src, err := sources.ReadFile(strings.ReplaceAll(file, "/", "-"))
		if err != nil {
			return fail(err)
		}
		v, err := parsePyAssignment(string(src))
		if err != nil || !v.dict {
			return fail(fmt.Errorf("%s: not a dict literal: %w", file, err))
		}
		model, kind, _ := strings.Cut(strings.TrimSuffix(file, ".py"), "/")
		kind = strings.TrimPrefix(kind, "prob_")
		for i := 0; i < len(v.items); i += 2 {
			key, val := v.items[i], v.items[i+1]
			var err error
			switch kind {
			case "start":
				var s, p string
				if s, err = pyState(key); err == nil {
					if p, err = pyFloat(val); err == nil {
						row(model+"-start", s, p)
					}
				}
			case "trans", "emit":
				var from string
				if from, err = pyState(key); err != nil || !val.dict {
					return fail(fmt.Errorf("%s: entry %d is not a state and a dict", file, i/2))
				}
				for j := 0; j < len(val.items) && err == nil; j += 2 {
					var to, p string
					if kind == "trans" {
						to, err = pyState(val.items[j])
					} else {
						to, err = pyStr(val.items[j])
					}
					if err == nil {
						if p, err = pyFloat(val.items[j+1]); err == nil {
							row(model+"-"+kind, from+"|"+to, p)
						}
					}
				}
				if len(val.items) == 0 && kind == "trans" {
					row(model+"-trans", from+"|", "")
				}
			case "char_state_tab":
				var char string
				if char, err = pyStr(key); err != nil || val.dict {
					return fail(fmt.Errorf("%s: entry %d is not a character and a tuple", file, i/2))
				}
				states := make([]string, 0, len(val.items))
				for _, s := range val.items {
					st, err := pyState(s)
					if err != nil {
						return fail(fmt.Errorf("%s %q: %w", file, char, err))
					}
					states = append(states, st)
				}
				row("posseg-chars", char, strings.Join(states, " "))
			default:
				return fail(fmt.Errorf("%s: unknown model file", file))
			}
			if err != nil {
				return fail(fmt.Errorf("%s entry %d: %w", file, i/2, err))
			}
		}
	}
	return datapack.Meta{Columns: []string{"kind", "key", "value"}, Keys: map[string][]string{}}, rows, nil
}

func JiebaOf(p *datapack.Pack) (*ops.Jieba, error) {
	return ops.NewJieba(func(each func(kind, key, value string) error) error {
		for r := range p.Rows() {
			if err := each(p.Value(r, "kind"), p.Value(r, "key"), p.Value(r, "value")); err != nil {
				return err
			}
		}
		return nil
	})
}
