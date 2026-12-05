package ops

import (
	"sync"
	"sync/atomic"
)

// Unit is a load unit of the tables built from code (launchpad docs/platform/performance.md section 2): nothing
// is built at package init, each unit builds its tables once, at start-up or on first use.
type Unit struct {
	Name string
	Load func()
}

func Units() []Unit {
	return []Unit{
		{"normalize", func() { halfwidthTable.get() }},
		{"charset-gb18030", func() { gbTables.get() }},
		{"charset-cjk", func() {
			big5Encode.get()
			eucKREncode.get()
			shiftJISEncode.get()
			jis0208Encode.get()
			jis0212Index.get()
			isoKatakanaIndex.get()
		}},
		{"charset-singlebyte", func() {
			for _, e := range singleByteEncodings() {
				singleByteTable(e)
			}
		}},
		{"romanize", func() { iso9.get(); bgnPCGN.get(); kanaSpellings.get() }},
		{"langid", func() { linguaTables.get() }},
	}
}

// lazy is a table built on first use; unlike a package-level sync.OnceValue it allocates nothing at init (Go
// 1.27.4, GODEBUG=inittrace=1).
type lazy[T any] struct {
	build func() T
	done  atomic.Bool
	mu    sync.Mutex
	v     T
}

func (l *lazy[T]) get() T {
	if l.done.Load() {
		return l.v
	}
	return l.slow()
}

func (l *lazy[T]) slow() T {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.done.Load() {
		l.v = l.build()
		l.done.Store(true)
	}
	return l.v
}
