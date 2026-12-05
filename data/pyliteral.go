package data

import (
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// pyValue is a value of the Python literal subset the jieba model files use (https://docs.python.org/3/reference/
// lexical_analysis.html#literals): str, float, tuple and dict. Dict entries keep their order.
type pyValue struct {
	str   *string
	num   *float64
	items []pyValue
	dict  bool
}

type pyParser struct {
	s string
	i int
}

func parsePyAssignment(src string) (pyValue, error) {
	_, rest, ok := strings.Cut(src, "P=")
	if !ok {
		return pyValue{}, fmt.Errorf("no P= assignment")
	}
	p := &pyParser{s: rest}
	v, err := p.value()
	if err != nil {
		return pyValue{}, err
	}
	p.space()
	if p.i != len(p.s) {
		return pyValue{}, fmt.Errorf("text after the literal at %d", p.i)
	}
	return v, nil
}

func (p *pyParser) space() {
	for p.i < len(p.s) && strings.IndexByte(" \t\r\n", p.s[p.i]) >= 0 {
		p.i++
	}
}

func (p *pyParser) fail(what string) error { return fmt.Errorf("%s at offset %d", what, p.i) }

func (p *pyParser) value() (pyValue, error) {
	p.space()
	if p.i >= len(p.s) {
		return pyValue{}, p.fail("end of input")
	}
	switch c := p.s[p.i]; {
	case c == '\'':
		s, err := p.str()
		return pyValue{str: &s}, err
	case c == '(' || c == '{':
		return p.container(c)
	case c == '-' || c >= '0' && c <= '9':
		j := p.i + 1
		for j < len(p.s) && strings.IndexByte("0123456789.e+-", p.s[j]) >= 0 {
			j++
		}
		f, err := strconv.ParseFloat(p.s[p.i:j], 64)
		if err != nil {
			return pyValue{}, p.fail("number")
		}
		p.i = j
		return pyValue{num: &f}, nil
	}
	return pyValue{}, p.fail("unexpected character")
}

func (p *pyParser) str() (string, error) {
	p.i++
	var b strings.Builder
	for p.i < len(p.s) {
		c := p.s[p.i]
		switch c {
		case '\'':
			p.i++
			return b.String(), nil
		case '\\':
			if p.i+1 >= len(p.s) {
				return "", p.fail("escape")
			}
			switch e := p.s[p.i+1]; e {
			case 'u':
				if p.i+6 > len(p.s) {
					return "", p.fail("\\u escape")
				}
				h, err := hex.DecodeString(p.s[p.i+2 : p.i+6])
				if err != nil {
					return "", p.fail("\\u escape")
				}
				b.WriteRune(rune(h[0])<<8 | rune(h[1]))
				p.i += 6
			case '\\', '\'':
				b.WriteByte(e)
				p.i += 2
			default:
				return "", p.fail("escape")
			}
		default:
			r, n := utf8.DecodeRuneInString(p.s[p.i:])
			b.WriteRune(r)
			p.i += n
		}
	}
	return "", p.fail("unterminated string")
}

func (p *pyParser) container(open byte) (pyValue, error) {
	closer := map[byte]byte{'(': ')', '{': '}'}[open]
	v := pyValue{dict: open == '{', items: []pyValue{}}
	p.i++
	for {
		p.space()
		if p.i < len(p.s) && p.s[p.i] == closer {
			p.i++
			return v, nil
		}
		item, err := p.value()
		if err != nil {
			return v, err
		}
		v.items = append(v.items, item)
		p.space()
		if v.dict {
			if p.i >= len(p.s) || p.s[p.i] != ':' {
				return v, p.fail("expected :")
			}
			p.i++
			val, err := p.value()
			if err != nil {
				return v, err
			}
			v.items = append(v.items, val)
			p.space()
		}
		if p.i < len(p.s) && p.s[p.i] == ',' {
			p.i++
			continue
		}
		if p.i < len(p.s) && p.s[p.i] == closer {
			p.i++
			return v, nil
		}
		return v, p.fail("expected , or closing bracket")
	}
}
