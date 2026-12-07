package ops

// runeTrie is laid out breadth first: the children of a node are consecutive, in rune order, from first[node].
type runeTrie struct {
	runes []rune
	first []uint32
	count []uint16
	value []int32
}

// trieBuilder builds a runeTrie from keys added in ascending order, each once, without holding them: the nodes of
// each depth are appended in key order, which is their breadth-first order, and done lays the depths end to end.
type trieBuilder struct {
	runes [][]rune
	count [][]uint16
	value [][]int32
	path  []rune
	keys  int32
}

func newTrieBuilder() *trieBuilder {
	// equivalent mutant: INVERT_NEGATIVES, ARITHMETIC_BASE: the root's value is never read, every walk takes a rune first
	return &trieBuilder{runes: [][]rune{{0}}, count: [][]uint16{{0}}, value: [][]int32{{-1}}}
}

// add adds the next key, which sorts after every key added before; its value is the number of keys before it.
func (b *trieBuilder) add(key string) {
	depth, common := 0, true
	for _, r := range key {
		if common && depth < len(b.path) && b.path[depth] == r {
			depth++
			continue
		}
		if common {
			common = false
			b.path = b.path[:depth]
		}
		if depth+1 == len(b.runes) {
			b.runes, b.count, b.value = append(b.runes, nil), append(b.count, nil), append(b.value, nil)
		}
		b.count[depth][len(b.count[depth])-1]++
		b.runes[depth+1] = append(b.runes[depth+1], r)
		b.count[depth+1] = append(b.count[depth+1], 0)
		b.value[depth+1] = append(b.value[depth+1], -1)
		b.path = append(b.path, r)
		depth++
	}
	b.path = b.path[:depth]
	b.value[depth][len(b.value[depth])-1] = b.keys
	b.keys++
}

func (b *trieBuilder) done() *runeTrie {
	n := 0
	for _, c := range b.count {
		n += len(c)
	}
	t := &runeTrie{runes: make([]rune, 0, n), first: make([]uint32, 0, n), count: make([]uint16, 0, n), value: make([]int32, 0, n)}
	for d := range b.count {
		next := uint32(len(t.runes) + len(b.count[d])) //nolint:gosec // a few million nodes
		for _, c := range b.count[d] {
			t.first = append(t.first, next)
			next += uint32(c)
		}
		t.runes, t.count, t.value = append(t.runes, b.runes[d]...), append(t.count, b.count[d]...), append(t.value, b.value[d]...)
		b.runes[d], b.count[d], b.value[d] = nil, nil, nil
	}
	return t
}

// newRuneTrie builds the trie of keys in ascending order, each once; a key's value is its index in keys.
func newRuneTrie(keys []string) *runeTrie {
	b := newTrieBuilder()
	for _, k := range keys {
		b.add(k)
	}
	return b.done()
}

// child gives the child of node for r, if it has one.
func (t *runeTrie) child(node int, r rune) (int, bool) {
	lo, hi := int(t.first[node]), int(t.first[node])+int(t.count[node])
	for lo < hi {
		m := (lo + hi) / 2
		switch {
		case t.runes[m] < r:
			lo = m + 1
		case t.runes[m] > r:
			hi = m
		default:
			return m, true
		}
	}
	return 0, false
}

func (t *runeTrie) lookup(key []rune) int32 {
	node := 0
	for _, r := range key {
		var ok bool
		if node, ok = t.child(node, r); !ok {
			return -1
		}
	}
	return t.value[node]
}
