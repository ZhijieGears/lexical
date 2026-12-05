package ops

import "slices"

type runeTrie struct {
	runes []rune
	first []uint32
	count []uint16
	value []int32
}

func newRuneTrie(keys [][]rune) *runeTrie {
	t := &runeTrie{runes: []rune{0}, first: []uint32{0}, count: []uint16{0}, value: []int32{-1}}
	type span struct{ node, lo, hi, depth int }
	queue := []span{{0, 0, len(keys), 0}}
	for len(queue) > 0 {
		s := queue[0]
		queue = queue[1:]
		lo := s.lo
		if lo < s.hi && len(keys[lo]) == s.depth {
			t.value[s.node] = int32(lo) //nolint:gosec // a few million keys at most
			lo++
		}
		t.first[s.node] = uint32(len(t.runes)) //nolint:gosec // under a few million nodes
		for lo < s.hi {
			r := keys[lo][s.depth]
			hi := lo + 1
			for hi < s.hi && keys[hi][s.depth] == r {
				hi++
			}
			child := len(t.runes)
			t.runes = append(t.runes, r)
			t.first = append(t.first, 0)
			t.count = append(t.count, 0)
			t.value = append(t.value, -1)
			t.count[s.node]++
			queue = append(queue, span{child, lo, hi, s.depth + 1})
			lo = hi
		}
	}
	t.runes, t.first, t.count, t.value = slices.Clip(t.runes), slices.Clip(t.first), slices.Clip(t.count), slices.Clip(t.value)
	return t
}

func (t *runeTrie) child(node int, r rune) int {
	lo, hi := int(t.first[node]), int(t.first[node])+int(t.count[node])
	for lo < hi {
		m := (lo + hi) / 2
		switch {
		case t.runes[m] < r:
			lo = m + 1
		case t.runes[m] > r:
			hi = m
		default:
			return m
		}
	}
	return -1
}

func (t *runeTrie) lookup(key []rune) int32 {
	node := 0
	for _, r := range key {
		if node = t.child(node, r); node < 0 {
			return -1
		}
	}
	return t.value[node]
}
